#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VENV_DIR="${SCRIPT_DIR}/.venv"

echo "===> Demo Bank FLE Demo Application"
echo ""

# Create venv if not exists
if [ ! -d "${VENV_DIR}" ]; then
    echo "===> Creating Python virtual environment..."
    python3 -m venv "${VENV_DIR}"
fi

echo "===> Activating virtual environment..."
source "${VENV_DIR}/bin/activate"

echo "===> Installing dependencies..."
pip install -q -r "${SCRIPT_DIR}/requirements.txt"

# Start Keycloak and Mock-Auth port-forwards in background if not already listening
PF_PIDS=()

if ! lsof -i :8180 >/dev/null 2>&1; then
    echo "===> Starting Keycloak port-forward on port 8180..."
    kubectl port-forward svc/keycloak -n apollo-system 8180:8080 >/dev/null 2>&1 &
    PF_PIDS+=($!)
fi

if ! lsof -i :8080 >/dev/null 2>&1; then
    echo "===> Starting Mock-Auth port-forward on port 8080..."
    kubectl port-forward svc/mock-auth -n apollo-system 8080:8080 >/dev/null 2>&1 &
    PF_PIDS+=($!)
fi

if [ ${#PF_PIDS[@]} -gt 0 ]; then
    trap "kill ${PF_PIDS[*]} 2>/dev/null || true" EXIT
    sleep 2
fi

echo ""
echo "============================================"
echo "  Demo Bank Field-Level Encryption Demo"
echo "  UI:       http://localhost:5050"
echo "  Keycloak: http://localhost:8180"
echo "  Router:   http://localhost:4000"
echo "============================================"
echo ""

export PORT=5050
export FLASK_APP="${SCRIPT_DIR}/app.py"
export FLASK_ENV=development
export ROUTER_URL="${ROUTER_URL:-http://localhost:4000/}"
export KEYCLOAK_URL="${KEYCLOAK_URL:-http://localhost:8180}"
export KEYCLOAK_REALM="${KEYCLOAK_REALM:-demo-b2c}"
export KEYS_DIR="${KEYS_DIR:-${SCRIPT_DIR}/../keys}"

python3 "${SCRIPT_DIR}/app.py"
