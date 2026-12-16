#!/bin/sh
set -eu
dir=$(mktemp -d)
export KUBECONFIG="$dir/admin.kubeconfig"
pid=""
stop() {
    if [ -n "$pid" ]; then
        kill "$pid" 2>/dev/null || true
        wait "$pid" || true
        pid=""
    fi
}
cleanup() {
    stop
    rm -rf "$dir"
}
trap cleanup EXIT
start() {
    bin/k3s server --data-dir "$dir" --node-ip 127.0.0.1 --server-role control --etcd-members local=https://127.0.0.1:2380 > "$dir/server.log" &
    pid=$!
    for i in $(seq 90); do
        kill -0 "$pid"
        if grep -q '^ready control=kube-scheduler' "$dir/server.log"; then return; fi
        sleep 1
    done
    exit 1
}
op() { bin/k3s operations --data-dir "$dir" "$@"; }
status() {
    printf 'Authorization: Bearer %s\n' "$1" | curl --cacert "$dir/tls/ca.crt" -H @- -o /dev/null -sS -w '%{http_code}' https://127.0.0.1:6443/v1-k3s/config
}
bin/k3s server --server-role init --node-ip 127.0.0.1 --data-dir "$dir"
start
bin/kubectl create secret generic lesson --from-literal=example=blue
if op check default/lesson; then exit 1; fi
old=$(cat "$dir/token")
test "$(status "$old")" = 200
stop
cp "$dir/tls/api.crt" "$dir/previous.crt"
cp "$dir/tls/ca.crt" "$dir/root.crt"
op certificate
if cmp -s "$dir/previous.crt" "$dir/tls/api.crt"; then exit 1; fi
cmp "$dir/root.crt" "$dir/tls/ca.crt"
op token
op rotate-key
start
test "$(status "$old")" = 401
test "$(status "$(cat "$dir/token")")" = 200
echo credentials-rotated=ok
op rewrite
op check default/lesson
stop
op rotate-key
start
test "$(bin/kubectl get secret lesson -o jsonpath='{.data.example}' | base64 -d)" = blue
op rewrite
op check default/lesson
echo encryption-rotated=ok
