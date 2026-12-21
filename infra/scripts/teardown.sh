#!/usr/bin/env bash
set -euo pipefail

CLUSTER_NAME="apollo-fle-cluster"
echo "===> Deleting Kind cluster '$CLUSTER_NAME'..."
kind delete cluster --name "$CLUSTER_NAME"

echo "===> Terminating local demo application & port-forward processes..."
pkill -f "python3.*app.py" || true
pkill -f "kubectl port-forward" || true

echo "===> Teardown complete."
