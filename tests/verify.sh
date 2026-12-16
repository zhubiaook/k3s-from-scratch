set -eu
./bin/k3s --help | grep -q agent
if ./bin/k3s server --invalid >/dev/null 2>&1; then exit 1; fi
out=$(sh scripts/demo.sh) || { printf "%s\n" "$out"; exit 1; }
printf '%s\n' "$out"
echo "$out" | grep -q 'role=server'
echo "$out" | grep -q 'role=agent'
echo "$out" | grep -q 'ready control=kube-apiserver'
echo "$out" | grep -q 'ready node=kubelet'
worker=$(echo "$out" | sed -n '/^role=agent/,$p')
case "$worker" in *control=*) exit 1;; esac
test "$(echo "$out" | grep -c '^stopped ')" -eq 15
config=$(mktemp)
trap 'rm -f "$config"' EXIT
printf 'node-name: from-file\n' > "$config"
unset K3S_NODE_NAME
./bin/k3s agent --config "$config" --print-config | grep -qx node-name=from-file
echo "$out" | grep -qx pong
echo "$out" | grep -q "^datastore=http:"
if ./bin/k3s server --token hidden --print-config | grep -q hidden; then exit 1; fi
echo "$out" | grep -q clusterID
echo "$out" | grep -q "^registered=blue cluster="
echo "$out" | grep -qx ok
echo "$out" | grep -qx blue
echo "$out" | grep -qx "ready node=containerd"
echo "$out" | grep -q "^containerd://"
echo "$out" | grep -q '^pod-ip=10\.42\.'
echo "$out" | grep -q 'Welcome to nginx!'
echo "$out" | grep -qx 'ready node=flannel'
echo "$out" | grep -q '^FLANNEL_SUBNET=10.42.'
echo "$out" | grep -qx service-http=ok
echo "$out" | grep -qx replacement-http=ok
test "$(echo "$out" | grep -Ec '^pod/rollout-[^ ]+$')" -eq 2
if echo "$out" | grep -q '^mock '; then exit 1; fi
test "$(echo "$out" | grep -c '^embedded ')" -eq 7
echo "$out" | grep -qx reverse=blue
echo "$out" | grep -qx cross-node-http=ok
echo "$out" | grep -qx policy-allowed=ok
echo "$out" | grep -qx manifest-recreated=ok
echo "$out" | grep -qx dns=ok
echo "$out" | grep -qx storage=ok
echo "$out" | grep -qx ingress=ok
echo "$out" | grep -qx servicelb=ok
echo "$out" | grep -qx metrics=ok
