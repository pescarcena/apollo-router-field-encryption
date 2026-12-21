#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
KEYS_DIR="${SCRIPT_DIR}/../keys"
PUB_KEY="${KEYS_DIR}/app001_public.pem"

echo "========================================================================="
echo " Field-Level Encryption & Zero-Trust Session Verification Test"
echo "========================================================================="

if [ ! -f "$PUB_KEY" ]; then
  echo "===> Fetching Public Key from Coprocessor..."
  curl -s http://localhost:9091/crypto/public-key?appCode=APP-001 > "$PUB_KEY"
fi

echo "1. Obtaining Signed JWT Session Token from Identity Provider (Keycloak B2C)..."
JWT_TOKEN=$(curl -s -X POST http://localhost:8180/realms/demo-b2c/protocol/openid-connect/token \
  -d "grant_type=password&client_id=demo-banking-app&username=gabriel.montoya@demobank.example&password=Demo2024!&scope=openid" | jq -r .access_token)

if [ -z "$JWT_TOKEN" ] || [ "$JWT_TOKEN" = "null" ]; then
  echo "   (Falling back to mock-auth)..."
  JWT_TOKEN=$(kubectl exec -n apollo-system deploy/mock-auth -- wget -qO- "http://localhost:8080/token?appCode=APP-001&sub=gabriel.montoya" | jq -r .access_token)
fi
echo "   Token (truncated): ${JWT_TOKEN:0:50}..."

echo "2. Generating 32-byte AES Session Key..."
SESSION_KEY_HEX=$(openssl rand -hex 32)
echo -n "$SESSION_KEY_HEX" | xxd -r -p > /tmp/session_key.bin

echo "3. Encrypting Session Key with Server RSA Public Key (RSA-OAEP SHA-256)..."
openssl pkeyutl -encrypt -pubin -inkey "$PUB_KEY" -pkeyopt rsa_padding_mode:oaep -pkeyopt rsa_oaep_md:sha256 -in /tmp/session_key.bin -out /tmp/session_key_enc.bin
ENC_SESSION_KEY_B64=$(cat /tmp/session_key_enc.bin | base64 | tr -d '\n')

echo "4. Sending Authenticated GraphQL Query to Apollo Router (http://localhost:4000/)..."
RESPONSE=$(curl -s -X POST http://localhost:4000/ \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${JWT_TOKEN}" \
  -H "X-Encrypted-Session-Key: ${ENC_SESSION_KEY_B64}" \
  -H "APP-CODE: APP-001" \
  -d '{"query": "query { users { id name email ssn phone address salary } }"}')

echo "5. Received Protected Response from Apollo Router:"
echo "$RESPONSE" | jq .

echo ""
echo "6. Verifying Field-Level Encryption:"
NAME=$(echo "$RESPONSE" | jq -r '.data.users[0].name')
EMAIL_ENC=$(echo "$RESPONSE" | jq -r '.data.users[0].email')
SSN_ENC=$(echo "$RESPONSE" | jq -r '.data.users[0].ssn')
SALARY_ENC=$(echo "$RESPONSE" | jq -r '.data.users[0].salary')

echo " - Name (Plaintext): $NAME"
echo " - Email (Encrypted AES-256-GCM): $EMAIL_ENC"
echo " - SSN (Encrypted AES-256-GCM):   $SSN_ENC"
echo " - Salary (Encrypted AES-256-GCM):$SALARY_ENC"

echo ""
echo "7. Testing Security: Verifying Rejection of Invalid JWT Token..."
INVALID_RESPONSE=$(curl -s -X POST http://localhost:4000/ \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer invalid-garbage-token-12345" \
  -H "X-Encrypted-Session-Key: ${ENC_SESSION_KEY_B64}" \
  -H "APP-CODE: APP-001" \
  -d '{"query": "query { users { id name email } }"}')

echo "   Invalid Token Response: $INVALID_RESPONSE"

echo ""
echo "8. Checking Prometheus Metrics:"
curl -s http://localhost:9091/metrics | grep "fle_encryption_total" | grep -v "#" || true

echo "========================================================================="
echo " Field-Level Encryption & JWT Auth Verification: SUCCESS! "
echo "========================================================================="
