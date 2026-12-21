#!/usr/bin/env python3
"""
k6 Test Data Generator
Generates a pool of unique RSA-OAEP encrypted AES-256 session keys and fetches JWT tokens
to simulate real multi-user concurrent traffic in k6 benchmarks.
"""

import os
import json
import base64
import urllib.request
import urllib.parse
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric import padding
from cryptography.hazmat.primitives import hashes, serialization

SCRIPT_DIR = Path(__file__).resolve().parent
ROOT_DIR = SCRIPT_DIR.parent.parent
KEYS_DIR = ROOT_DIR / "keys"
KEYCLOAK_URL = os.getenv("KEYCLOAK_URL", "http://localhost:30180")
KEYCLOAK_REALM = os.getenv("KEYCLOAK_REALM", "demo-b2c")
KEYCLOAK_CLIENT_ID = os.getenv("KEYCLOAK_CLIENT_ID", "demo-banking-app")
MOCK_AUTH_URL = os.getenv("MOCK_AUTH_URL", "http://localhost:30088")

POOL_SIZE = int(os.getenv("K6_KEY_POOL_SIZE", "300"))


def load_public_key():
    pub_path = KEYS_DIR / "app001_public.pem"
    if not pub_path.exists():
        raise FileNotFoundError(f"RSA Public Key not found at {pub_path}")
    with open(pub_path, "rb") as f:
        return serialization.load_pem_public_key(f.read())


def generate_session_keys_pool(pub_key, count=300):
    print(f"===> Generating pool of {count} unique RSA-OAEP encrypted AES-256 session keys...")
    pool = []
    for _ in range(count):
        raw_aes_key = os.urandom(32)
        encrypted_key = pub_key.encrypt(
            raw_aes_key,
            padding.OAEP(
                mgf=padding.MGF1(algorithm=hashes.SHA256()),
                algorithm=hashes.SHA256(),
                label=None,
            ),
        )
        pool.append(base64.b64encode(encrypted_key).decode("ascii"))
    return pool


def get_token(username, password="Demo2024!"):
    # 1. Try Keycloak via in-cluster pod execution
    try:
        import subprocess
        post_data = f"client_id={KEYCLOAK_CLIENT_ID}&username={username}&password={password}&grant_type=password"
        cmd = f'kubectl exec -n apollo-system deploy/subgraph -- wget -qO- --post-data="{post_data}" "http://keycloak.apollo-system.svc.cluster.local:8080/realms/{KEYCLOAK_REALM}/protocol/openid-connect/token"'
        output = subprocess.check_output(cmd, shell=True, timeout=10).decode("utf-8")
        body = json.loads(output)
        if "access_token" in body:
            return body["access_token"]
    except Exception:
        pass

    # 2. Try Keycloak via HTTP on host
    try:
        url = f"{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/protocol/openid-connect/token"
        data = urllib.parse.urlencode({
            "grant_type": "password",
            "client_id": KEYCLOAK_CLIENT_ID,
            "username": username,
            "password": password,
            "scope": "openid",
        }).encode("utf-8")
        req = urllib.request.Request(url, data=data, method="POST")
        with urllib.request.urlopen(req, timeout=2) as resp:
            if resp.status == 200:
                body = json.loads(resp.read().decode("utf-8"))
                return body.get("access_token")
    except Exception as e:
        print(f"⚠️ Warning: Failed to obtain token for {username}: {e}")

    return None


def main():
    pub_key = load_public_key()
    keys_pool = generate_session_keys_pool(pub_key, POOL_SIZE)

    # Save keys pool
    keys_pool_path = SCRIPT_DIR / "session_keys_pool.json"
    with open(keys_pool_path, "w") as f:
        json.dump(keys_pool, f)
    print(f"✅ Saved {len(keys_pool)} encrypted session keys to {keys_pool_path.name}")

    # For backward compatibility
    with open(SCRIPT_DIR / "session_key.b64", "w") as f:
        f.write(keys_pool[0])

    # Generate tokens for multiple user personas
    users = [
        "gabriel.montoya@demobank.example",
        "rcaceres@demobank.example",
        "tbenavides@demobank.example",
    ]
    tokens = []
    for user in users:
        token = get_token(user)
        if token:
            tokens.append(token)
            print(f"✅ Obtained JWT token for {user}")

    if not tokens:
        print("⚠️ No tokens obtained, k6 will run without JWT Authorization header or with mock tokens.")
        tokens = ["mock-jwt-token"]

    tokens_pool_path = SCRIPT_DIR / "tokens_pool.json"
    with open(tokens_pool_path, "w") as f:
        json.dump(tokens, f)
    print(f"✅ Saved {len(tokens)} JWT tokens to {tokens_pool_path.name}")

    # For backward compatibility
    with open(SCRIPT_DIR / "session_token.jwt", "w") as f:
        f.write(tokens[0])

    print("🚀 k6 test data ready for multi-user load testing!")


if __name__ == "__main__":
    main()
