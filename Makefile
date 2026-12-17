.DEFAULT_GOAL := help

.PHONY: help check fix build run clean

help: ## Show available targets (default)
	@printf 'Usage: make <target>\n\n'
	@awk -F ':.*## ' '/^[a-zA-Z0-9_-]+:.*## / {printf "  %-8s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

check: ## Check code quality and dependency integrity
	scripts/check.sh

fix: ## Fix code and formatting issues and tidy dependencies
	scripts/fix.sh

build: ## Build the k3s executable
	scripts/build.sh

run: ## Run the k3s server and agent locally
	scripts/run.sh

clean: ## Remove build artifacts
	scripts/clean.sh
