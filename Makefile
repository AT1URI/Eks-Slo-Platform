.PHONY: test-backend test-operator test-all build-operator validate-yaml

test-backend:
	cd apps/backend && pytest -v

test-operator:
	cd operator && go vet ./... && go test -race -v ./...

build-operator:
	cd operator && go build -o bin/slo-guard-operator ./main.go

test-all: test-backend test-operator

up-local:
	docker compose up --build -d

down-local:
	docker compose down -v

load-test:
	k6 run benchmarks/k6-load-test.js
