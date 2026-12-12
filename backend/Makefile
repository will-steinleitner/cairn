GOCMD=go
INTEGRATION_PACKAGE=./internal/integration
UNIT_PACKAGES=$(shell $(GOCMD) list ./... | grep -v '/internal/integration$$')

.PHONY: help
help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

.PHONY: test
test: ## Run all unit tests
	$(GOCMD) test $(UNIT_PACKAGES) -coverprofile=coverage.out
