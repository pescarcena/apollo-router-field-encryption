#!/usr/bin/env bash
set -euo pipefail

CLUSTER_NAME="apollo-fle-cluster"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"

echo "===> Building Subgraph Docker Image..."
docker build -t apollo-subgraph:latest "${ROOT_DIR}/subgraph"

echo "===> Building FLE Coprocessor Docker Image..."
docker build -t fle-coprocessor:latest "${ROOT_DIR}/coprocessor"

echo "===> Loading images into Kind cluster '$CLUSTER_NAME'..."
kind load docker-image apollo-subgraph:latest --name "$CLUSTER_NAME"
kind load docker-image fle-coprocessor:latest --name "$CLUSTER_NAME"

echo "===> Images loaded successfully into Kind!"
