#!/bin/bash
# Fix and format code

set -e

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
GO_FILES=$(find "${ROOT_DIR}" -name '*.go')

cd "${ROOT_DIR}"
go mod tidy
go vet -fix ./...
go fix ./...
gofmt -s -l -w ${GO_FILES}
goimports -w ${GO_FILES}
