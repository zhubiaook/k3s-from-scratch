set -eu
./bin/k3s --help | grep -q agent
if ./bin/k3s server --invalid >/dev/null 2>&1; then exit 1; fi
sh scripts/demo.sh | tee /dev/stderr | grep -q 'role=agent'
