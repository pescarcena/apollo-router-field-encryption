import os
import json
import time
import base64
import requests
import jwt as pyjwt
from flask import Flask, render_template, jsonify, request
from cryptography.hazmat.primitives.asymmetric import padding
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

app = Flask(__name__)

# ============================================================
# Configuration
# ============================================================
ROUTER_URL = os.getenv("ROUTER_URL", "http://localhost:4000/")
KEYCLOAK_URL = os.getenv("KEYCLOAK_URL", "http://localhost:8180")
KEYCLOAK_REALM = os.getenv("KEYCLOAK_REALM", "demo-b2c")
KEYCLOAK_CLIENT_ID = os.getenv("KEYCLOAK_CLIENT_ID", "demo-banking-app")
MOCK_AUTH_URL = os.getenv("MOCK_AUTH_URL", "http://localhost:8080")
KEYS_DIR = os.getenv("KEYS_DIR", os.path.join(os.path.dirname(os.path.dirname(__file__)), "keys"))

TOKEN_ENDPOINT = f"{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/protocol/openid-connect/token"
JWKS_ENDPOINT = f"{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/protocol/openid-connect/certs"

# ============================================================
# Helpers
# ============================================================

def load_public_key():
    """Load the RSA public key for session key encryption."""
    pub_path = os.path.join(KEYS_DIR, "app001_public.pem")
    if not os.path.exists(pub_path):
        return None
    with open(pub_path, "rb") as f:
        return serialization.load_pem_public_key(f.read())


def get_auth_token(username, password):
    """Obtain JWT token from Keycloak via ROPC flow (simulates B2C).

    Returns (token, error, provider) so the UI shows the identity provider actually used.
    """
    # Try Keycloak first
    try:
        resp = requests.post(TOKEN_ENDPOINT, data={
            "grant_type": "password",
            "client_id": KEYCLOAK_CLIENT_ID,
            "username": username,
            "password": password,
            "scope": "openid"
        }, timeout=5)
        if resp.status_code == 200:
            data = resp.json()
            return data.get("access_token"), None, "Keycloak B2C"
    except Exception:
        pass

    # Fallback to mock-auth
    try:
        resp = requests.get(f"{MOCK_AUTH_URL}/token", params={
            "appCode": "APP-001",
            "sub": username.split("@")[0] if "@" in username else username
        }, timeout=5)
        if resp.status_code == 200:
            data = resp.json()
            return data.get("access_token"), None, "Mock Auth"
    except Exception as e:
        return None, str(e), None

    return None, "Authentication failed with all providers", None


def decode_jwt_unsafe(token):
    """Decode JWT without verification (for display purposes)."""
    try:
        header = pyjwt.get_unverified_header(token)
        payload = pyjwt.decode(token, options={"verify_signature": False})
        return {"header": header, "payload": payload}
    except Exception as e:
        return {"error": str(e)}


def execute_fle_flow(token, query, limit=20, offset=0, corrupt_key=False, corrupt_token=False, expired_token=False, wrong_issuer=False, wrong_audience=False, no_session_key=False, path_traversal=False):
    """Execute the full FLE flow and return all intermediate results."""
    result = {
        "steps": [],
        "timings": {},
        "encrypted_response": None,
        "decrypted_response": None,
        "error": None,
    }

    # Step 1: Prepare token
    used_token = token
    if expired_token:
        # Generate an expired token payload (expired 1 hour ago)
        past_time = int(time.time()) - 3600
        if used_token and "." in used_token:
            parts = used_token.split(".")
            if len(parts) >= 2:
                try:
                    padding_needed = (4 - len(parts[1]) % 4) % 4
                    payload_json = json.loads(base64.urlsafe_b64decode(parts[1] + "=" * padding_needed).decode())
                    payload_json["exp"] = past_time
                    payload_json["iat"] = past_time - 300
                    new_payload_b64 = base64.urlsafe_b64encode(json.dumps(payload_json).encode()).decode().rstrip("=")
                    used_token = f"{parts[0]}.{new_payload_b64}.{parts[2] if len(parts) > 2 else 'expired_sig'}"
                except Exception:
                    used_token = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJnYWJyaWVsLm1vbnRveWFAZGVtb2JhbmsuZXhhbXBsZSIsImF1ZCI6ImFwb2xsby1yb3V0ZXIiLCJpc3MiOiJodHRwOi8vbG9jYWxob3N0OjgxODAvcmVhbG1zL2RlbW8tYjJjIiwiZXhwIjoxNTAwMDAwMDAwfQ.invalid_signature"
        else:
            used_token = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJnYWJyaWVsLm1vbnRveWFAZGVtb2JhbmsuZXhhbXBsZSIsImF1ZCI6ImFwb2xsby1yb3V0ZXIiLCJpc3MiOiJodHRwOi8vbG9jYWxob3N0OjgxODAvcmVhbG1zL2RlbW8tYjJjIiwiZXhwIjoxNTAwMDAwMDAwfQ.invalid_signature"
        result["steps"].append({
            "step": "Validación de Token",
            "status": "⏱️ Token JWT Expirado (Caducado)",
            "detail": "El token venció hace 3,600s (1 hora antes). El Coprocesador Go aplicará la política Zero-Trust (Fail-Close) y rechazará la petición."
        })
    elif corrupt_token:
        # Alter the signature bytes so RS256 verification fails
        if len(used_token) > 20:
            used_token = used_token[:-16] + "A" * 16
        else:
            used_token = "invalid.jwt.token"
        result["steps"].append({
            "step": "Firma Digital",
            "status": "⚠️ Firma RS256 Alterada (Tampering)",
            "detail": "La firma criptográfica fue modificada por un atacante. La validación contra el JWKS de Keycloak fallará inmediatamente."
        })
    elif wrong_issuer:
        # Create unverified token with wrong issuer
        result["steps"].append({
            "step": "Emisor Desconocido",
            "status": "⚠️ Emisor no Confiable (iss)",
            "detail": "iss='https://evil-idp.example' no coincide con el emisor confiable del clúster."
        })
        used_token = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJodHRwczovL2V2aWwtaWRwLmV4YW1wbGUiLCJhdWQiOiJhcG9sbG8tcm91dGVyIiwiZXhwIjoxOTk5OTk5OTk5fQ.invalid"
    elif wrong_audience:
        result["steps"].append({
            "step": "Audiencia Inválida",
            "status": "⚠️ Audiencia no Autorizada (aud)",
            "detail": "aud='unauthorized-app' no coincide con la audiencia esperada ('apollo-router')."
        })
        used_token = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJodHRwOi8vbG9jYWxob3N0OjgxODAvcmVhbG1zL2RlbW8tYjJjIiwiYXVkIjoidW5hdXRob3JpemVkLWFwcCIsImV4cCI6MTk5OTk5OTk5OX0.invalid"
    else:
        result["steps"].append({
            "step": "Token JWT de Sesión",
            "status": "✅ Token OIDC Válido",
            "detail": f"Token RS256 emitido correctamente ({len(used_token)} caracteres)"
        })

    # Step 2: Generate AES session key
    t0 = time.time()
    aes_key = os.urandom(32)
    result["aes_key_hex"] = aes_key.hex()
    result["steps"].append({
        "step": "Generación de Llave Efímera",
        "status": "✅ Llave AES-256 Generada",
        "detail": f"Llave simétrica en RAM del cliente: {aes_key[:8].hex()}..."
    })
    result["timings"]["key_gen_ms"] = round((time.time() - t0) * 1000, 2)

    # Step 3: Encrypt session key with RSA public key
    t0 = time.time()
    pub_key = load_public_key()
    if pub_key is None:
        result["error"] = "RSA public key not found"
        return result

    encrypted_session_key = pub_key.encrypt(
        aes_key,
        padding.OAEP(mgf=padding.MGF1(algorithm=hashes.SHA256()), algorithm=hashes.SHA256(), label=None)
    )
    encrypted_session_key_b64 = base64.b64encode(encrypted_session_key).decode()

    if corrupt_key:
        # Corrupt the encrypted key to simulate MITM
        corrupted = bytearray(encrypted_session_key)
        corrupted[10] ^= 0xFF
        corrupted[20] ^= 0xFF
        encrypted_session_key_b64 = base64.b64encode(bytes(corrupted)).decode()
        result["steps"].append({
            "step": "Cifrado de Llave (RSA-OAEP)",
            "status": "⚠️ Llave Alterada en Tránsito (MITM)",
            "detail": "El ciphertext de la llave fue corrompido en red. El Coprocesador Go fallará al desencapsularla."
        })
    else:
        result["steps"].append({
            "step": "Cifrado de Llave (RSA-OAEP)",
            "status": "✅ Llave AES Envuelta con RSA Público",
            "detail": f"Ciphertext seguro para cabecera HTTP: {encrypted_session_key_b64[:36]}..."
        })
    result["timings"]["rsa_encrypt_ms"] = round((time.time() - t0) * 1000, 2)

    # Step 4: Build GraphQL request
    if not query:
        query = f"query {{ users(limit: {limit}, offset: {offset}) {{ id name email ssn phone address salary department }} }}"

    headers = {"Content-Type": "application/json"}
    app_code = "APP-001"

    if path_traversal:
        app_code = "../../etc/passwd"
        result["steps"].append({
            "step": "Validación de Seguridad",
            "status": "⚠️ Inyección Maliciosa en APP-CODE",
            "detail": f"APP-CODE='{app_code}' intentando path traversal. El Coprocesador lo rechazará vía regex."
        })

    if not no_session_key:
        headers["X-Encrypted-Session-Key"] = encrypted_session_key_b64
        headers["APP-CODE"] = app_code
    else:
        result["steps"].append({
            "step": "Cabeceras de Seguridad",
            "status": "⚠️ Ausencia de X-Encrypted-Session-Key (Bypass Attack)",
            "detail": "Intento de evadir cifrado. El Coprocesador bloqueará la entrega de datos sensibles (Fail-Close)."
        })

    if used_token:
        headers["Authorization"] = f"Bearer {used_token}"

    result["steps"].append({
        "step": "Envío de Consulta GraphQL",
        "status": "📤 Enviando Petición a Apollo Router",
        "detail": query[:80] + "..."
    })

    # Prepare detailed outgoing request for technical validation
    curl_header_lines = " \\\n  ".join([f"-H \"{k}: {v}\"" for k, v in headers.items()])
    escaped_body = json.dumps({"query": query})
    curl_command = f"curl -X POST {ROUTER_URL} \\\n  {curl_header_lines} \\\n  -d '{escaped_body}'"

    result["outgoing_request"] = {
        "url": ROUTER_URL,
        "method": "POST",
        "headers": headers,
        "query": query,
        "body": {"query": query},
        "curl": curl_command
    }

    # Step 5: Send to Apollo Router
    t0 = time.time()
    try:
        resp = requests.post(ROUTER_URL, json={"query": query}, headers=headers, timeout=15)
        result["timings"]["router_total_ms"] = round((time.time() - t0) * 1000, 2)
        result["http_status"] = resp.status_code
        result["encrypted_response"] = resp.json()
        result["steps"].append({
            "step": "Respuesta de Apollo Router",
            "status": f"📥 HTTP {resp.status_code}",
            "detail": f"Tamaño de respuesta: {len(resp.text)} bytes"
        })
    except Exception as e:
        result["error"] = f"Router request failed: {str(e)}"
        return result

    # Step 6: Client-side decryption (if we have valid data)
    encrypted_data = result["encrypted_response"]
    if encrypted_data and encrypted_data.get("data") and not no_session_key and not corrupt_key and not corrupt_token and not expired_token:
        t0 = time.time()
        try:
            decrypted = decrypt_response(encrypted_data["data"], aes_key)
            result["decrypted_response"] = {"data": decrypted}
            result["steps"].append({
                "step": "Descifrado en Navegador",
                "status": "✅ Datos Sensibles Descifrados en RAM",
                "detail": "Descifrado local AES-256-GCM instantáneo en el dispositivo cliente"
            })
        except Exception as e:
            result["steps"].append({
                "step": "Descifrado en Navegador",
                "status": "❌ Falló el descifrado local",
                "detail": str(e)
            })
        result["timings"]["client_decrypt_ms"] = round((time.time() - t0) * 1000, 2)

    return result


def decrypt_response(data, aes_key):
    """Recursively decrypt AES-256-GCM encrypted fields in response."""
    encrypted_fields = {"email", "ssn", "phone", "salary", "accountnumber", "accountNumber"}

    if isinstance(data, dict):
        result = {}
        for k, v in data.items():
            if k.lower().replace("_", "") in {f.lower() for f in encrypted_fields} and isinstance(v, str):
                try:
                    ciphertext = base64.b64decode(v)
                    aesgcm = AESGCM(aes_key)
                    nonce = ciphertext[:12]
                    ct = ciphertext[12:]
                    plaintext = aesgcm.decrypt(nonce, ct, None)
                    result[k] = plaintext.decode("utf-8")
                except Exception:
                    result[k] = v  # Keep encrypted if decryption fails
            else:
                result[k] = decrypt_response(v, aes_key)
        return result
    elif isinstance(data, list):
        return [decrypt_response(item, aes_key) for item in data]
    return data


# ============================================================
# Routes
# ============================================================

@app.route("/")
def index():
    return render_template("index.html")


@app.route("/demo2")
def demo2():
    return render_template("demo2.html")


@app.route("/api/crypto/public-key", methods=["GET"])
def get_public_key_endpoint():
    """Serve RSA public key to simulate GET /crypto/public-key?appCode=APP-001."""
    app_code = request.args.get("appCode", "APP-001")
    pub_path = os.path.join(KEYS_DIR, "app001_public.pem")
    if not os.path.exists(pub_path):
        # Fallback to general public.pem
        pub_path = os.path.join(KEYS_DIR, "public.pem")

    if not os.path.exists(pub_path):
        return jsonify({"error": f"Public key not found for {app_code}"}), 404

    with open(pub_path, "r") as f:
        pem_content = f.read()

    return jsonify({
        "appCode": app_code,
        "algorithm": "RSA-OAEP-SHA256 (2048-bit)",
        "keyFormat": "X.509 PEM (PKIX)",
        "cacheTtlSeconds": 86400,
        "publicKeyPem": pem_content.strip(),
        "status": "active"
    })


@app.route("/api/auth/login", methods=["POST"])
def login():
    body = request.json or {}
    username = body.get("username", "gabriel.montoya@demobank.example")
    password = body.get("password", "Demo2024!")

    t0 = time.time()
    token, error, provider = get_auth_token(username, password)
    elapsed = round((time.time() - t0) * 1000, 2)

    if error:
        return jsonify({"error": error, "elapsed_ms": elapsed}), 401

    decoded = decode_jwt_unsafe(token)
    return jsonify({
        "access_token": token,
        "decoded": decoded,
        "elapsed_ms": elapsed,
        "provider": provider
    })


@app.route("/api/auth/token-info", methods=["POST"])
def token_info():
    body = request.json or {}
    token = body.get("token", "")
    if not token:
        return jsonify({"error": "No token provided"}), 400
    decoded = decode_jwt_unsafe(token)
    return jsonify(decoded)


@app.route("/api/fle/execute", methods=["POST"])
def fle_execute():
    body = request.json or {}
    token = body.get("token", "")
    query = body.get("query", "")
    limit = body.get("limit", 20)
    offset = body.get("offset", 0)
    scenario = body.get("scenario", "happy_path")

    # Map scenarios to flags
    flags = {
        "happy_path": {},
        "no_sensitive_fields": {"query": f"query {{ users(limit: {limit}, offset: {offset}) {{ id name address department }} }}"},
        "mixed_fields": {"query": f"query {{ users(limit: {limit}, offset: {offset}) {{ name email salary address }} }}"},
        "pagination": {},
        "accounts_by_user": {"query": 'query { accounts(ownerId: "1") { id accountNumber balance currency accountType status } }'},
        "expired_token": {"expired_token": True},
        "invalid_signature": {"corrupt_token": True},
        "wrong_issuer": {"wrong_issuer": True},
        "wrong_audience": {"wrong_audience": True},
        "corrupt_key": {"corrupt_key": True},
        "no_headers": {"no_session_key": True},
        "path_traversal": {"path_traversal": True},
    }

    scenario_flags = flags.get(scenario, {})
    custom_query = scenario_flags.pop("query", query)

    result = execute_fle_flow(
        token=token,
        query=custom_query,
        limit=limit,
        offset=offset,
        **scenario_flags
    )
    return jsonify(result)


@app.route("/api/health/check", methods=["GET"])
def health_check():
    components = {}

    # Check Router
    try:
        r = requests.post(ROUTER_URL, json={"query": "{ __typename }"}, timeout=3)
        components["apollo_router"] = {"status": "UP", "latency_ms": round(r.elapsed.total_seconds() * 1000, 1)}
    except Exception as e:
        components["apollo_router"] = {"status": "DOWN", "error": str(e)}

    # Check Keycloak
    try:
        r = requests.get(f"{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/.well-known/openid-configuration", timeout=3)
        components["keycloak"] = {"status": "UP" if r.status_code == 200 else "DOWN", "latency_ms": round(r.elapsed.total_seconds() * 1000, 1)}
    except Exception:
        # Try mock-auth
        try:
            r = requests.get(f"{MOCK_AUTH_URL}/.well-known/jwks.json", timeout=3)
            components["identity_provider"] = {"status": "UP (Mock Auth)", "latency_ms": round(r.elapsed.total_seconds() * 1000, 1)}
        except Exception as e:
            components["identity_provider"] = {"status": "DOWN", "error": str(e)}

    # Check Coprocessor
    try:
        r = requests.get("http://localhost:9091/metrics", timeout=3)
        components["coprocessor"] = {"status": "UP" if r.status_code == 200 else "DOWN", "latency_ms": round(r.elapsed.total_seconds() * 1000, 1)}
    except Exception as e:
        components["coprocessor"] = {"status": "DOWN", "error": str(e)}

    # Check RSA Key
    pub_key = load_public_key()
    components["rsa_key"] = {"status": "UP" if pub_key else "DOWN"}

    return jsonify(components)


@app.route("/api/metrics/live", methods=["GET"])
def metrics_live():
    try:
        r = requests.get("http://localhost:9091/metrics", timeout=3)
        lines = r.text.strip().split("\n")
        metrics = {}
        for line in lines:
            if line.startswith("#"):
                continue
            if "fle_" in line or "vault_" in line or "session_key" in line:
                parts = line.split(" ")
                if len(parts) >= 2:
                    metrics[parts[0]] = parts[1]
        return jsonify(metrics)
    except Exception as e:
        return jsonify({"error": str(e)}), 500


if __name__ == "__main__":
    port = int(os.getenv("PORT", "5050"))
    app.run(host="0.0.0.0", port=port, debug=True)
