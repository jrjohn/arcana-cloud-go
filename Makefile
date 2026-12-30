.PHONY: all build run test test-unit test-integration test-jobs test-coverage test-coverage-html test-ci test-report test-report-quick test-report-ci test-open-report clean proto openapi docker docker-compose test-env-up test-env-down help

# Variables
APP_NAME := arcana-cloud-go
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "1.0.0")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-w -s -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := gofmt

# Directories
CMD_DIR := ./cmd/server
BIN_DIR := ./bin
PROTO_DIR := ./api/proto
PROTO_OUT := ./api/proto/pb

# Go tools, the generators in the same versions as in the Dockerfiles
AIR_VERSION := v1.68.0
PROTOC_GEN_GO_VERSION := v1.36.12
PROTOC_GEN_GO_GRPC_VERSION := v1.6.2

all: clean build

## build: Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)

## run: Run the application
run: build
	@echo "Running $(APP_NAME)..."
	$(BIN_DIR)/$(APP_NAME)

## dev: Run with hot reload (needs MySQL, Redis and the secrets, see README "Quick Start")
dev: proto
	$(GOCMD) run github.com/air-verse/air@$(AIR_VERSION) \
		--build.cmd "$(GOBUILD) -o ./tmp/main $(CMD_DIR)" --build.entrypoint ./tmp/main

## test: Run all unit tests (requires Redis)
test:
	@echo "Running all unit tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...

## test-unit: Run unit tests without external dependencies
test-unit:
	@echo "Running unit tests (no external dependencies)..."
	$(GOTEST) -v -race -short -coverprofile=coverage.out ./...

## test-jobs: Run only job system tests
test-jobs:
	@echo "Running job system tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./internal/jobs/...

## test-integration: Run tests/integration in Docker, as CI does (all databases, layered gRPC tiers)
test-integration:
	docker compose -f docker-compose.ci.yml build app
	@export CI_DB_ROOT_PASSWORD=$$(openssl rand -hex 16) CI_DB_PASSWORD=$$(openssl rand -hex 16) \
		JWT_SECRET=$$(openssl rand -hex 32) GRPC_SHARED_SECRET=$$(openssl rand -hex 32) \
		GO_IMAGE=localhost:5000/arcana/go-app:1.0.0; \
	stack="docker compose -p arcana-ci-go-grpc -f deployment/layered/docker-compose-ci-grpc.yml --profile integration"; \
	$$stack run --rm --build integration-tests; rc=$$?; \
	$$stack down -v --rmi local; exit $$rc

## test-integration-only: Run integration tests (assumes env is already up)
test-integration-only:
	@echo "Running integration tests (environment must be running)..."
	$(GOTEST) -v -race -tags=integration -coverprofile=coverage.integration.out ./tests/integration/...

## test-coverage: Generate coverage report for all tests
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@echo "Coverage report generated: coverage.out"

## test-coverage-html: Generate HTML coverage report
test-coverage-html: test-coverage
	@echo "Generating HTML coverage report..."
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"
	@$(GOCMD) tool cover -func=coverage.out | tail -1

## test-coverage-jobs: Generate coverage for job system only
test-coverage-jobs:
	@echo "Generating job system coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.jobs.out -covermode=atomic ./internal/jobs/...
	$(GOCMD) tool cover -html=coverage.jobs.out -o coverage.jobs.html
	@echo "Job system coverage report: coverage.jobs.html"
	@$(GOCMD) tool cover -func=coverage.jobs.out | tail -1

## test-ci: Run all tests, with everything they need in Docker
test-ci: test-env-up
	@rc=0; \
	export TEST_DB_PASSWORD=arcana_test TEST_REQUIRE_SERVICES=redis,mysql,postgresql,mongodb; \
	$(GOTEST) -race -coverprofile=coverage.out -covermode=atomic ./... || rc=1; \
	$(MAKE) test-env-down; \
	$(MAKE) test-integration || rc=1; exit $$rc

## test-env-up: Start Redis, MySQL, PostgreSQL and MongoDB for tests and wait until they answer
test-env-up:
	docker compose -f docker-compose.test.yml up -d --wait

## test-env-down: Stop and remove them
test-env-down:
	docker compose -f docker-compose.test.yml down -v

## test-bench: Run benchmarks
test-bench:
	@echo "Running benchmarks..."
	$(GOTEST) -v -bench=. -benchmem -run=^$$ ./internal/jobs/...

## test-bench-jobs: Run job system benchmarks
test-bench-jobs:
	@echo "Running job system benchmarks..."
	$(GOTEST) -v -bench=. -benchmem -run=^$$ ./internal/jobs/...

## test-report: Generate fancy HTML test reports to docs directory
test-report:
	@echo "Generating comprehensive test report..."
	@chmod +x scripts/generate-test-report.sh
	@./scripts/generate-test-report.sh

## test-report-quick: Generate quick test report (unit tests only)
test-report-quick:
	@echo "Generating quick test report..."
	@mkdir -p docs/coverage docs/test-reports
	@set -o pipefail; $(GOTEST) -v -race -short -coverprofile=docs/coverage/coverage.out -covermode=atomic ./... 2>&1 | tee docs/test-reports/test-output.txt; rc=$$?; \
		[ $$rc -eq 0 ] || echo "WARNING: tests failed (exit $$rc); report still generated"
	$(GOCMD) tool cover -html=docs/coverage/coverage.out -o docs/coverage/coverage.html
	$(GOCMD) tool cover -func=docs/coverage/coverage.out > docs/coverage/coverage-func.txt
	@echo "Report generated: docs/coverage/coverage.html"
	@$(GOCMD) tool cover -func=docs/coverage/coverage.out | tail -1

## test-report-ci: Generate CI-compatible test report with JUnit XML
test-report-ci:
	@echo "Generating CI test report..."
	@mkdir -p docs/coverage docs/test-reports
	@if command -v gotestsum > /dev/null; then \
		gotestsum --junitfile docs/test-reports/junit.xml --format testname -- -v -race -coverprofile=docs/coverage/coverage.out -covermode=atomic ./...; \
	else \
		echo "Installing gotestsum..."; \
		go install gotest.tools/gotestsum@latest; \
		gotestsum --junitfile docs/test-reports/junit.xml --format testname -- -v -race -coverprofile=docs/coverage/coverage.out -covermode=atomic ./...; \
	fi
	$(GOCMD) tool cover -html=docs/coverage/coverage.out -o docs/coverage/coverage.html
	$(GOCMD) tool cover -func=docs/coverage/coverage.out > docs/coverage/coverage-func.txt
	@echo "Reports generated in docs/ directory"

## test-open-report: Open test report in browser
test-open-report:
	@if [ -f docs/test-reports/summary.html ]; then \
		open docs/test-reports/summary.html 2>/dev/null || xdg-open docs/test-reports/summary.html 2>/dev/null || echo "Open docs/test-reports/summary.html in your browser"; \
	elif [ -f docs/coverage/coverage.html ]; then \
		open docs/coverage/coverage.html 2>/dev/null || xdg-open docs/coverage/coverage.html 2>/dev/null || echo "Open docs/coverage/coverage.html in your browser"; \
	else \
		echo "No report found. Run 'make test-report' first."; \
	fi

## lint: Run linters
lint:
	@echo "Running linters..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "Installing golangci-lint..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run ./...; \
	fi

## fmt: Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

## proto: Generate the gRPC code, which is not in git (requires protoc)
proto:
	@command -v protoc > /dev/null || { echo "protoc not found: brew install protobuf, or apt install protobuf-compiler"; exit 1; }
	@echo "Generating protobuf code..."
	@mkdir -p $(PROTO_OUT) $(BIN_DIR)
	GOBIN=$(abspath $(BIN_DIR)) $(GOCMD) install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	GOBIN=$(abspath $(BIN_DIR)) $(GOCMD) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)
	PATH="$(abspath $(BIN_DIR)):$$PATH" protoc --go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
		-I $(PROTO_DIR) $(PROTO_DIR)/*.proto

## deps: Download dependencies and generate the gRPC code
deps: proto
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html coverage.integration.out coverage.jobs.out coverage.jobs.html

## docker: Build Docker image
docker:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest .

## docker-compose: Run with Docker Compose (monolithic)
docker-compose:
	@echo "Starting with Docker Compose..."
	docker compose -f deployment/docker/docker-compose.yaml up --build

## docker-compose-layered: Run with Docker Compose (layered)
docker-compose-layered:
	@echo "Starting with Docker Compose (layered)..."
	docker compose -f deployment/docker/docker-compose.layered.yaml up --build

## docker-compose-down: Stop Docker Compose
docker-compose-down:
	docker compose -f deployment/docker/docker-compose.yaml down -v

## k8s-deploy: Deploy to Kubernetes
k8s-deploy:
	@echo "Deploying to Kubernetes..."
	kubectl apply -f deployment/kubernetes/namespace.yaml
	kubectl apply -f deployment/kubernetes/configmap.yaml
	@# Secret is not committed: create it once with random values (kept on later deploys)
	kubectl -n arcana-cloud get secret arcana-cloud-secrets >/dev/null 2>&1 || \
		kubectl -n arcana-cloud create secret generic arcana-cloud-secrets \
			--from-literal=JWT_SECRET="$$(openssl rand -hex 32)" \
			--from-literal=ARCANA_DATABASE_USER=arcana \
			--from-literal=ARCANA_DATABASE_PASSWORD="$$(openssl rand -hex 16)" \
			--from-literal=ARCANA_REDIS_PASSWORD=
	kubectl apply -f deployment/kubernetes/deployment.yaml
	kubectl apply -f deployment/kubernetes/hpa.yaml
	kubectl apply -f deployment/kubernetes/ingress.yaml

## k8s-delete: Delete from Kubernetes
k8s-delete:
	@echo "Deleting from Kubernetes..."
	kubectl delete -f deployment/kubernetes/ --ignore-not-found

## openapi: Regenerate api/openapi/openapi.json (served at /api-docs/openapi.json) from @Router annotations
SWAG_VERSION := v2.0.0-rc5
openapi:
	@echo "Generating OpenAPI document..."
	go run github.com/swaggo/swag/v2/cmd/swag@$(SWAG_VERSION) init --v3.1 -q -g main.go \
		-d ./cmd/server,./internal/controller/http,./internal/dto/request,./internal/dto/response \
		--outputTypes json -o api/openapi
	mv api/openapi/swagger.json api/openapi/openapi.json

## migrate: Run database migrations
migrate:
	@echo "Running migrations..."
	$(GOBUILD) -o $(BIN_DIR)/migrate ./cmd/migrate
	$(BIN_DIR)/migrate up

## help: Show this help message
help:
	@echo "Arcana Cloud Go - Available commands:"
	@echo ""
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
