#!/bin/bash
# Check code quality

set -e

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"

cd "${ROOT_DIR}"
go mod verify
go vet -fix -diff ./...
go fix -diff ./...
golangci-lint run ./...
