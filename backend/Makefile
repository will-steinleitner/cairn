GOCMD=go
INTEGRATION_PACKAGE=./internal/integration
UNIT_PACKAGES=$(shell $(GOCMD) list ./... | grep -v '/internal/integration$$')
BINARY_DIR=bin

.PHONY: clean
clean: ## Clean up all build artifacts
	$(GOCMD) clean
	rm -rf $(BINARY_DIR) coverage.out

.PHONY: test
test: ## Run all unit tests
	$(GOCMD) test $(UNIT_PACKAGES) -coverprofile=coverage.out

.PHONY: build
build: build-server ## Build all

.PHONY: build-server
build-server: ## Build server application
	mkdir -p $(BINARY_DIR)
	$(GOCMD) build -o $(BINARY_DIR)/server ./cmd/server/

.PHONY: test-integration
test-integration: ## Run all integration tests
	$(GOCMD) test -count=1 $(INTEGRATION_PACKAGE) -coverpkg=./... -coverprofile=coverage-integration.out

.PHONY: help
help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
