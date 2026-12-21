.PHONY: setup kind-up vault-init build load-images deploy teardown test test-k6 test-k6-5k status logs postgres db-seed keycloak demo demo3

CLUSTER_NAME ?= apollo-fle-cluster

setup: kind-up postgres db-seed build load-images deploy keycloak vault-init
	@echo "================================================================"
	@echo " Apollo Router + FLE Coprocessor Stack Ready!"
	@echo " GraphQL Endpoint:    http://localhost:4000/ (or http://localhost:30080/)"
	@echo " Vault UI / API:      http://localhost:8200"
	@echo " Redis:               localhost:6379"
	@echo " PostgreSQL:          localhost:30432"
	@echo " Keycloak (B2C):      http://localhost:30180 (admin / admin)"
	@echo " Prometheus:          http://localhost:9090"
	@echo " Grafana:             http://localhost:3000 (admin / admin)"
	@echo " Coprocessor Metrics: http://localhost:9091/metrics"
	@echo " Demo App:            make demo → http://localhost:5050"
	@echo "================================================================"

kind-up:
	@chmod +x infra/scripts/*.sh
	@./infra/scripts/setup-kind.sh

vault-init:
	@sleep 3
	@./infra/scripts/setup-vault.sh

postgres:
	@echo "===> Deploying PostgreSQL..."
	kubectl apply -f infra/k8s/postgres-deployment.yaml
	kubectl wait --for=condition=ready pod -l app=postgres -n apollo-system --timeout=90s

db-seed:
	@echo "===> Seeding database with 1000 users..."
	@chmod +x infra/db/init-db.sh
	@./infra/db/init-db.sh

keycloak:
	@echo "===> Creating Keycloak realm ConfigMap..."
	kubectl create configmap keycloak-realm-config \
		--from-file=demo-b2c-realm.json=infra/k8s/keycloak-realm.json \
		-n apollo-system --dry-run=client -o yaml | kubectl apply -f -
	@echo "===> Deploying Keycloak OIDC (B2C Simulation)..."
	kubectl apply -f infra/k8s/keycloak-deployment.yaml
	kubectl wait --for=condition=ready pod -l app=keycloak -n apollo-system --timeout=180s

build:
	@echo "===> Building Go services locally..."
	cd coprocessor && go build -o /dev/null ./cmd/coprocessor
	cd subgraph && go build -o /dev/null ./cmd/subgraph
	cd infra/mock-auth && go build -o /dev/null .
	@echo "===> Building Docker images..."
	docker build -t apollo-subgraph:latest ./subgraph
	docker build -t fle-coprocessor:latest ./coprocessor
	docker build -t mock-auth:latest ./infra/mock-auth

load-images:
	@echo "===> Loading images into Kind..."
	kind load docker-image apollo-subgraph:latest --name $(CLUSTER_NAME)
	kind load docker-image fle-coprocessor:latest --name $(CLUSTER_NAME)
	kind load docker-image mock-auth:latest --name $(CLUSTER_NAME)
	kind load docker-image ghcr.io/apollographql/router:v2.16.0 --name $(CLUSTER_NAME)

deploy:
	@echo "===> Deploying Mock Auth (JWKS) & Subgraph..."
	kubectl apply -f infra/k8s/mock-auth-deployment.yaml
	kubectl apply -f infra/k8s/subgraph-deployment.yaml
	@echo "===> Deploying Apollo Router with Helm..."
	helm upgrade --install apollo-router ./infra/helm/apollo-router -n apollo-system
	@echo "===> Waiting for pods to become ready..."
	kubectl wait --for=condition=ready pod -l app=mock-auth -n apollo-system --timeout=90s || true
	kubectl wait --for=condition=ready pod -l app=subgraph -n apollo-system --timeout=90s || true
	kubectl wait --for=condition=ready pod -l app=apollo-router -n apollo-system --timeout=90s || true

teardown:
	@./infra/scripts/teardown.sh

test:
	cd coprocessor && go test ./... -v -cover
	cd subgraph && go test ./... -v -cover

test-k6:
	@echo "===> Generating dynamic multi-user session keys pool and JWT tokens for k6..."
	@if [ -d ".venv" ]; then .venv/bin/python3 tests/k6/generate-k6-data.py; else python3 tests/k6/generate-k6-data.py; fi
	@echo "===> Running k6 realistic multi-user load test..."
	@docker run --rm -i -v "$(PWD)/tests/k6:/scripts" --network host grafana/k6:latest run /scripts/query-encryption-realistic.js

test-k6-5k:
	@echo "===> Generating dynamic multi-user session keys pool and JWT tokens for k6..."
	@if [ -d ".venv" ]; then .venv/bin/python3 tests/k6/generate-k6-data.py; else python3 tests/k6/generate-k6-data.py; fi
	@echo "===> Running progressive 5K concurrent users load test (1k -> 5k)..."
	@docker run --rm -i -v "$(PWD)/tests/k6:/scripts" --network host grafana/k6:latest run /scripts/load-test-5k.js

demo:
	@chmod +x demo/run-demo.sh
	@cd demo && ./run-demo.sh

demo3:
	@chmod +x demo3/run-demo3.sh
	@./demo3/run-demo3.sh

status:
	@echo "=== apollo-system ==="
	kubectl get pods,svc -n apollo-system
	@echo "\n=== vault ==="
	kubectl get pods,svc -n vault
	@echo "\n=== monitoring ==="
	kubectl get pods,svc -n monitoring

logs:
	kubectl logs -l app=apollo-router -n apollo-system -c router -f
