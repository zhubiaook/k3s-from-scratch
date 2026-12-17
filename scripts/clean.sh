#!/bin/bash
# Remove build artifacts

set -e

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"

cd "${ROOT_DIR}"
rm -rf bin
