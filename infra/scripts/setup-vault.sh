#!/usr/bin/env bash
set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-http://localhost:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-root-token}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
KEYS_DIR="${SCRIPT_DIR}/../../keys"

mkdir -p "${KEYS_DIR}"

echo "===> Generating 2048-bit RSA Keypair for APP-001..."
openssl genpkey -algorithm RSA -out "${KEYS_DIR}/app001_private.pem" -pkeyopt rsa_keygen_bits:2048
openssl rsa -pubout -in "${KEYS_DIR}/app001_private.pem" -out "${KEYS_DIR}/app001_public.pem"

echo "===> Generating 32-byte AES Cache Key..."
openssl rand -hex 32 > "${KEYS_DIR}/cache_key.hex"

echo "===> Writing RSA Private Key & Cache Key to Vault..."
PRIV_KEY_ESCAPED=$(cat "${KEYS_DIR}/app001_private.pem" | awk '{printf "%s\\n", $0}')
PUB_KEY_ESCAPED=$(cat "${KEYS_DIR}/app001_public.pem" | awk '{printf "%s\\n", $0}')
CACHE_KEY=$(cat "${KEYS_DIR}/cache_key.hex")

curl -s --header "X-Vault-Token: ${VAULT_TOKEN}" \
     --request POST \
     --data "{\"data\": {\"private_key\": \"${PRIV_KEY_ESCAPED}\", \"public_key\": \"${PUB_KEY_ESCAPED}\", \"cache_key\": \"${CACHE_KEY}\"}}" \
     "${VAULT_ADDR}/v1/secret/data/keys/APP-001" | jq . || true

echo "===> Vault initialized successfully with APP-001 keys!"
