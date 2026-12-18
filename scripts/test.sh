#!/bin/bash
# Run all tests

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"

cd "${ROOT_DIR}" || {
    printf "change directory to %s failed", "${ROOT_DIR}"
    exit 1
}

# Run go test quietly, print its output to stderr only on failure.
gotest() {
    local out status
    out=$(go test "$@" 2>&1)
    status=$?
    if [[ "$status" -ne 0 ]]; then
        printf "%s\n" "$out" >&2
    fi
    return $status
}

gotest -failfast -race ./...
