set -eu
./bin/k3s --help | grep -q agent
if ./bin/k3s server --invalid >/dev/null 2>&1; then exit 1; fi
out=$(sh scripts/demo.sh)
printf '%s\n' "$out"
echo "$out" | grep -q 'role=server'
echo "$out" | grep -q 'role=agent'
echo "$out" | grep -q 'mock control=kube-apiserver'
echo "$out" | grep -q 'mock node=kubelet'
worker=$(./bin/k3s agent)
case "$worker" in *control=*) exit 1;; esac
