.PHONY: test coverage coverage-html lint build clean install help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=socketeer
COVERAGE_FILE=coverage.txt
COVERAGE_HTML=coverage.html

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

test: ## Run unit tests
	$(GOTEST) -v -race ./...

test-coverage: ## Run tests with coverage
	$(GOTEST) -v -race -coverprofile=$(COVERAGE_FILE) -covermode=atomic -coverpkg=./... ./...

coverage: test-coverage ## Generate coverage report
	$(GOCMD) tool cover -func=$(COVERAGE_FILE)

coverage-html: test-coverage ## Generate HTML coverage report
	$(GOCMD) tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "Coverage report generated: $(COVERAGE_HTML)"

coverage-summary: test-coverage ## Display coverage summary
	@echo "=== Coverage Summary ==="
	@$(GOCMD) tool cover -func=$(COVERAGE_FILE) | grep total
	@echo ""
	@echo "=== Package Coverage ==="
	@$(GOCMD) tool cover -func=$(COVERAGE_FILE)

lint: ## Run linters
	golangci-lint run --timeout=5m --config=.golangci.yml

fmt: ## Format code
	gofmt -s -w .
	goimports -w .

vet: ## Run go vet
	$(GOCMD) vet ./...

build: ## Build the binary
	$(GOBUILD) -o $(BINARY_NAME) -v ./main.go

build-all: ## Build for all platforms
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-linux-amd64 ./main.go
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-darwin-amd64 ./main.go
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BINARY_NAME)-darwin-arm64 ./main.go
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-windows-amd64.exe ./main.go

install: ## Install the binary
	$(GOCMD) install ./main.go

clean: ## Clean build artifacts
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-*
	rm -f $(COVERAGE_FILE)
	rm -f $(COVERAGE_HTML)
	rm -f coverage*.out
	rm -rf dist/

deps: ## Download dependencies
	$(GOMOD) download
	$(GOMOD) tidy

ci: lint test coverage ## Run CI checks locally

integration-test: ## Run integration tests
	$(GOTEST) -v -race -tags=integration ./internal/server/...

benchmark: ## Run benchmarks
	$(GOTEST) -bench=. -benchmem ./...

.DEFAULT_GOAL := help
