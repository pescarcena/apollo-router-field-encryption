#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="apollo-system"
PG_POD=""
DB_NAME="demo_banking"
DB_USER="demo_app"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "===> Waiting for PostgreSQL to be ready..."
kubectl wait --for=condition=ready pod -l app=postgres -n "$NAMESPACE" --timeout=90s

PG_POD=$(kubectl get pods -n "$NAMESPACE" -l app=postgres -o jsonpath='{.items[0].metadata.name}')
echo "===> PostgreSQL pod: $PG_POD"

echo "===> Applying database schema..."
kubectl cp "${SCRIPT_DIR}/schema.sql" "$NAMESPACE/$PG_POD:/tmp/schema.sql"
kubectl exec -n "$NAMESPACE" "$PG_POD" -- psql -U "$DB_USER" -d "$DB_NAME" -f /tmp/schema.sql

echo "===> Seeding 1000 users and ~1500 accounts..."
kubectl cp "${SCRIPT_DIR}/seed.sql" "$NAMESPACE/$PG_POD:/tmp/seed.sql"
kubectl exec -n "$NAMESPACE" "$PG_POD" -- psql -U "$DB_USER" -d "$DB_NAME" -f /tmp/seed.sql

echo "===> Verifying data counts..."
USER_COUNT=$(kubectl exec -n "$NAMESPACE" "$PG_POD" -- psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT count(*) FROM users;")
ACCT_COUNT=$(kubectl exec -n "$NAMESPACE" "$PG_POD" -- psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT count(*) FROM accounts;")

echo "===> Database seeded: ${USER_COUNT// /} users, ${ACCT_COUNT// /} accounts"
