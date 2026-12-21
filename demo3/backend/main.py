import os
import time
import httpx
import jwt as pyjwt
from pathlib import Path
from typing import Optional, Dict, Any
from fastapi import FastAPI, HTTPException, Request, Response, Depends
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from dotenv import load_dotenv

load_dotenv()

# ============================================================
# Configuration
# ============================================================
BASE_DIR = Path(__file__).resolve().parent.parent.parent
KEYS_DIR = os.getenv("KEYS_DIR", str(BASE_DIR / "keys"))
ROUTER_URL = os.getenv("ROUTER_URL", "http://localhost:4000/")
KEYCLOAK_URL = os.getenv("KEYCLOAK_URL", "http://localhost:8180")
KEYCLOAK_REALM = os.getenv("KEYCLOAK_REALM", "demo-b2c")
KEYCLOAK_CLIENT_ID = os.getenv("KEYCLOAK_CLIENT_ID", "demo-banking-app")
MOCK_AUTH_URL = os.getenv("MOCK_AUTH_URL", "http://localhost:8080")

TOKEN_ENDPOINT = f"{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/protocol/openid-connect/token"

app = FastAPI(
    title="Demo Bank FLE Demo 3 — Banking API Gateway",
    description="FastAPI Backend for Demo 3 React Banking Portal with Zero-Trust Field-Level Encryption",
    version="1.0.0"
)

# CORS Configuration for React Frontend
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# ============================================================
# Schemas
# ============================================================
class LoginRequest(BaseModel):
    username: str = "gabriel.montoya@demobank.example"
    password: str = "Demo2024!"

class GraphQLRequest(BaseModel):
    query: str
    variables: Optional[Dict[str, Any]] = None
    operationName: Optional[str] = None

# ============================================================
# Helpers
# ============================================================
def load_public_key_pem(app_code: str = "APP-001") -> str:
    key_path = Path(KEYS_DIR) / f"{app_code.lower().replace('-', '')}_public.pem"
    if not key_path.exists():
        key_path = Path(KEYS_DIR) / "app001_public.pem"
    if not key_path.exists():
        key_path = Path(KEYS_DIR) / "public.pem"
    if not key_path.exists():
        raise HTTPException(status_code=404, detail=f"Public key for {app_code} not found")
    return key_path.read_text().strip()

# ============================================================
# Endpoints
# ============================================================

@app.get("/api/health")
async def health():
    status = {"status": "UP", "timestamp": int(time.time()), "services": {}}
    async with httpx.AsyncClient(timeout=3.0) as client:
        # Check Router
        try:
            r = await client.post(ROUTER_URL, json={"query": "{ __typename }"})
            status["services"]["apollo_router"] = {"status": "UP" if r.status_code == 200 else "ERROR", "latency_ms": round(r.elapsed.total_seconds() * 1000, 1)}
        except Exception as e:
            status["services"]["apollo_router"] = {"status": "DOWN", "error": str(e)}

        # Check Keycloak
        try:
            r = await client.get(f"{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/.well-known/openid-configuration")
            status["services"]["keycloak"] = {"status": "UP" if r.status_code == 200 else "DOWN"}
        except Exception:
            status["services"]["keycloak"] = {"status": "DOWN"}

    return status

@app.get("/api/crypto/public-key")
async def get_public_key(appCode: str = "APP-001"):
    """
    Public Key distribution endpoint.
    Web and mobile clients invoke this to download the RSA-OAEP public key.
    """
    pem = load_public_key_pem(appCode)
    return {
        "appCode": appCode,
        "algorithm": "RSA-OAEP-SHA256 (2048-bit)",
        "keyFormat": "X.509 PEM (PKIX)",
        "cacheTtlSeconds": 86400,
        "publicKeyPem": pem,
        "status": "active"
    }

@app.post("/api/auth/login")
async def login(req: LoginRequest):
    """
    Simulates Demo Bank B2C Identity Provider login.
    Returns access_token and decoded profile.
    """
    async with httpx.AsyncClient(timeout=5.0) as client:
        token = None
        # Try Keycloak first
        try:
            resp = await client.post(
                TOKEN_ENDPOINT,
                data={
                    "grant_type": "password",
                    "client_id": KEYCLOAK_CLIENT_ID,
                    "username": req.username,
                    "password": req.password,
                    "scope": "openid"
                }
            )
            if resp.status_code == 200:
                token = resp.json().get("access_token")
        except Exception:
            pass

        # Fallback to mock-auth
        if not token:
            try:
                sub = req.username.split("@")[0] if "@" in req.username else req.username
                resp = await client.get(f"{MOCK_AUTH_URL}/token", params={"appCode": "APP-001", "sub": sub})
                if resp.status_code == 200:
                    token = resp.json().get("access_token")
            except Exception as e:
                raise HTTPException(status_code=401, detail=f"Authentication failed: {str(e)}")

        if not token:
            raise HTTPException(status_code=401, detail="Invalid credentials")

        # Decode token claims (unverified for client profile display)
        try:
            payload = pyjwt.decode(token, options={"verify_signature": False})
        except Exception:
            payload = {"sub": req.username, "preferred_username": req.username}

        return {
            "access_token": token,
            "token_type": "Bearer",
            "expires_in": payload.get("exp", 0) - int(time.time()),
            "user": {
                "sub": payload.get("sub"),
                "name": payload.get("name", req.username.split("@")[0].capitalize()),
                "email": payload.get("email", req.username),
                "preferred_username": payload.get("preferred_username", req.username),
                "roles": payload.get("resource_access", {}).get(KEYCLOAK_CLIENT_ID, {}).get("roles", ["customer"]),
            }
        }

@app.post("/api/graphql")
async def graphql_proxy(request: Request, body: GraphQLRequest):
    """
    GraphQL Proxy to Apollo Router.
    Preserves and forwards all security headers:
    - Authorization (Bearer JWT)
    - X-Encrypted-Session-Key (RSA-OAEP wrapped AES-256 key)
    - APP-CODE (APP-001)
    """
    headers = {
        "Content-Type": "application/json",
    }
    for header_name in ["authorization", "x-encrypted-session-key", "app-code", "x-demo-channel"]:
        if val := request.headers.get(header_name):
            headers[header_name] = val

    payload = {"query": body.query}
    if body.variables:
        payload["variables"] = body.variables
    if body.operationName:
        payload["operationName"] = body.operationName

    async with httpx.AsyncClient(timeout=15.0) as client:
        try:
            resp = await client.post(ROUTER_URL, json=payload, headers=headers)
            return Response(
                content=resp.content,
                status_code=resp.status_code,
                media_type="application/json",
                headers={
                    "X-Proxied-By": "DemoBank-FastAPI-Gateway",
                    "X-Apollo-Status": str(resp.status_code)
                }
            )
        except Exception as e:
            raise HTTPException(status_code=502, detail=f"Failed to connect to Apollo Router: {str(e)}")

if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("BACKEND_PORT", "8050"))
    uvicorn.run("main:app", host="0.0.0.0", port=port, reload=True)
