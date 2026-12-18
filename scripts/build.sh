#!/bin/bash
# Build the k3s binary

set -e

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
SCRIPT_DIR="${ROOT_DIR}/scripts"

"${SCRIPT_DIR}"/check.sh

cd "${ROOT_DIR}"
go build -o bin/k3s .
