.PHONY: all run test run-all help

# Default action displays help
all: help

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@awk 'BEGIN {FS = ":.*##"; printf ""} /^[a-zA-Z_-]+:.*?##/ { printf "  %-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

fmt: ## format all files
	@gofmt -w -s -l .

test: ## Run tests for all days
	@for d in $$(ls -d -- */ | grep -v inputs); do \
		go test ./$$d/...; \
	done

run-all: ## Run all days automatically
	@for d in $$(ls -d -- day*); do \
		echo ""; \
		echo "Running $$d..."; \
		go run ./$$d ./inputs/$$d.txt; \
		echo "----------------"; \
	done

run: ## Run a single day (e.g., make run DAY=02)
	@if [ -z "$(DAY)" ]; then \
		echo "Usage: make run DAY=02"; \
		exit 1; \
	fi
	go run ./day$(DAY) ./inputs/day$(DAY).txt
