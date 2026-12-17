#!/bin/bash
# Run k3s

set -e

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
SCRIPT_DIR="${ROOT_DIR}/scripts"

"${SCRIPT_DIR}"/build.sh

"${ROOT_DIR}"/bin/k3s server
"${ROOT_DIR}"/bin/k3s agent
