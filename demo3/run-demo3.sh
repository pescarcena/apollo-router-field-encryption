#!/bin/bash
set -euo pipefail

# ============================================================
# Demo Bank FLE Demo 3 Launcher (React + FastAPI + Apollo Router)
# ============================================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

echo "===> Demo Bank Field-Level Encryption — Demo 3 (Production React Portal)"

# 1. Virtual Environment Setup
VENV_DIR="${ROOT_DIR}/.venv"
if [ ! -d "${VENV_DIR}" ]; then
    echo "===> Creating Python virtual environment..."
    python3 -m venv "${VENV_DIR}"
fi

source "${VENV_DIR}/bin/activate"

# 2. Install Backend Dependencies
echo "===> Installing FastAPI backend dependencies..."
pip install -q -r "${SCRIPT_DIR}/backend/requirements.txt"

# 3. Install Frontend Dependencies
echo "===> Installing React frontend dependencies..."
cd "${SCRIPT_DIR}/frontend"
npm install --silent
cd "${ROOT_DIR}"

# 4. Ensure Port Forwards are active
cleanup() {
    echo ""
    echo "===> Stopping Demo 3 servers..."
    if [ -n "${BACKEND_PID:-}" ]; then kill "${BACKEND_PID}" 2>/dev/null || true; fi
    if [ -n "${FRONTEND_PID:-}" ]; then kill "${FRONTEND_PID}" 2>/dev/null || true; fi
    if [ -n "${KEYCLOAK_PF_PID:-}" ]; then kill "${KEYCLOAK_PF_PID}" 2>/dev/null || true; fi
    if [ -n "${MOCK_AUTH_PF_PID:-}" ]; then kill "${MOCK_AUTH_PF_PID}" 2>/dev/null || true; fi
    exit 0
}
trap cleanup SIGINT SIGTERM EXIT

if ! nc -z localhost 8180 2>/dev/null; then
    echo "===> Starting Keycloak port-forward on port 8180..."
    kubectl port-forward -n apollo-system svc/keycloak 8180:8080 >/dev/null 2>&1 &
    KEYCLOAK_PF_PID=$!
    sleep 1
fi

if ! nc -z localhost 8080 2>/dev/null; then
    echo "===> Starting Mock-Auth port-forward on port 8080..."
    kubectl port-forward -n apollo-system svc/mock-auth 8080:8080 >/dev/null 2>&1 &
    MOCK_AUTH_PF_PID=$!
    sleep 1
fi

# 5. Start FastAPI Backend in background
echo "===> Starting FastAPI backend on http://localhost:8050..."
cd "${SCRIPT_DIR}/backend"
python3 -m uvicorn main:app --host 0.0.0.0 --port 8050 --reload >/dev/null 2>&1 &
BACKEND_PID=$!
cd "${ROOT_DIR}"

# Wait for backend to be ready
sleep 1.5

# 6. Start Vite React Frontend
echo ""
echo "============================================================"
echo "  Demo Bank Banca por Internet — Demo 3 (React + FastAPI + FLE)"
echo "  Frontend App:     http://localhost:5030"
echo "  Backend API:      http://localhost:8050"
echo "  Apollo Router:    http://localhost:4000"
echo "============================================================"
echo ""

cd "${SCRIPT_DIR}/frontend"
npm run dev -- --host 0.0.0.0 --port 5030
