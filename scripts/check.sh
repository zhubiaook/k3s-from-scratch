#!/bin/bash
# Check code quality

set -e

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
SCRIPT_DIR="${ROOT_DIR}/scripts"

cd "${ROOT_DIR}"
go mod verify
go vet -fix -diff ./...
go fix -diff ./...
golangci-lint run ./...

"${SCRIPT_DIR}"/test.sh
