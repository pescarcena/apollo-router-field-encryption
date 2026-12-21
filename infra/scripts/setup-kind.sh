#!/usr/bin/env bash
set -euo pipefail

CLUSTER_NAME="apollo-fle-cluster"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"

echo "===> Checking if Kind cluster '$CLUSTER_NAME' already exists..."
if kind get clusters | grep -q "^${CLUSTER_NAME}$"; then
  echo "===> Cluster '$CLUSTER_NAME' already exists. Skipping creation."
else
  echo "===> Creating Kind cluster '$CLUSTER_NAME'..."
  kind create cluster --name "$CLUSTER_NAME" --config "${ROOT_DIR}/infra/kind/cluster-config.yaml"
fi

kubectl cluster-info --context "kind-${CLUSTER_NAME}"

echo "===> Applying Namespaces..."
kubectl apply -f "${ROOT_DIR}/infra/k8s/namespace.yaml"

echo "===> Deploying Vault..."
kubectl apply -f "${ROOT_DIR}/infra/k8s/vault-deployment.yaml"

echo "===> Deploying Redis + Redis Exporter..."
kubectl apply -f "${ROOT_DIR}/infra/k8s/redis-deployment.yaml"

echo "===> Deploying Prometheus..."
kubectl apply -f "${ROOT_DIR}/infra/monitoring/prometheus/prometheus-config.yaml"
kubectl apply -f "${ROOT_DIR}/infra/monitoring/prometheus/prometheus-deploy.yaml"

echo "===> Deploying Grafana..."
kubectl apply -f "${ROOT_DIR}/infra/monitoring/grafana/grafana-provisioning.yaml"
kubectl apply -f "${ROOT_DIR}/infra/monitoring/grafana/grafana-dashboards-cm.yaml"
kubectl apply -f "${ROOT_DIR}/infra/monitoring/grafana/grafana-deploy.yaml"

echo "===> Deploying Metrics Server for HPA..."
kubectl apply -f "${ROOT_DIR}/infra/k8s/metrics-server.yaml"

echo "===> Waiting for Vault & Redis pods to be ready..."
kubectl wait --for=condition=ready pod -l app=vault -n vault --timeout=90s || true
kubectl wait --for=condition=ready pod -l app=redis -n apollo-system --timeout=90s || true

echo "===> Base infrastructure deployed successfully!"
echo "Vault available at: http://localhost:8200"
echo "Redis available at: localhost:6379"
echo "Prometheus available at: http://localhost:9090"
echo "Grafana available at: http://localhost:3000 (admin/admin)"
