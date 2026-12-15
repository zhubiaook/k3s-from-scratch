set -eu
dir=$(mktemp -d)
pids=""
cleanup() {
    for pid in $pids; do kill "$pid" 2>/dev/null || true; wait "$pid" || true; done
    rm -rf "$dir"
}
trap cleanup EXIT
wait_for_worker() {
    tries=0
    until grep -q 'mock node=kube-proxy' "$1"; do
        kill -0 "$server" || exit 1
        tries=$((tries+1))
        [ "$tries" -lt 2000 ] || { cat "$1"; exit 1; }
        sleep .05
    done
}
./bin/k3s server --listen 127.0.0.1:0 --data-dir "$dir" > "$dir/server.log" &
server=$!
pids=$server
wait_for_worker "$dir/server.log"
./bin/ctr --address "$dir/run/containerd.sock" --namespace k8s.io plugins ls | grep "io.containerd.grpc.v1.*cri.*ok"
./bin/ctr --address "$dir/run/containerd.sock" --namespace k8s.io images ls -q
curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 https://127.0.0.1:6444/readyz
echo
export KUBECONFIG="$dir/admin.kubeconfig"
./bin/k3s kubectl create configmap lesson --from-literal=color=blue
./bin/k3s kubectl get configmap lesson -o jsonpath="{.data.color}"
echo
./bin/k3s kubectl wait --for=create sa/default --timeout=60s
./bin/k3s kubectl create deployment lesson --image=nginx:1.27-alpine --replicas=2
./bin/k3s kubectl wait --for=jsonpath='{.status.replicas}'=2 deployment/lesson --timeout=60s
./bin/k3s kubectl get pods -l app=lesson -o name
./bin/k3s kubectl create -f - <<'YAML'
apiVersion: v1
kind: Node
metadata:
  name: classroom
  labels:
    kubernetes.io/hostname: classroom
    kubernetes.io/os: linux
YAML
./bin/k3s kubectl patch node classroom --subresource=status --type=merge -p '{"status":{
  "capacity":{"cpu":"4","memory":"4Gi","pods":"20"},
  "allocatable":{"cpu":"4","memory":"4Gi","pods":"20"},
  "conditions":[{"type":"Ready","status":"True","reason":"TeachingFixture","message":"Synthetic capacity"}]
}}'
./bin/k3s kubectl patch node classroom --type=merge -p '{"spec":{"taints":[]}}'
./bin/k3s kubectl wait --for=jsonpath='{.spec.nodeName}'=classroom pod -l app=lesson --timeout=45s
./bin/k3s kubectl get pods -l app=lesson -o jsonpath='{range .items[*]}{.spec.nodeName}{"\n"}{end}'
url=$(sed -n "s/^supervisor=//p" "$dir/server.log")
curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 "$url/ping"
status=$(curl --cacert "$dir/tls/ca.crt" -sS --max-time 5 -o /dev/null -w '%{http_code}' -H 'Authorization: Bearer invalid' "$url/v1-k3s/config")
test "$status" = 401
export K3S_TOKEN="$(cat "$dir/token")"
curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 -H "Authorization: Bearer $K3S_TOKEN" "$url/v1-k3s/config"
./bin/k3s agent --server "$url" --ca-file "$dir/tls/ca.crt" --node-name blue --data-dir "$dir/worker" > "$dir/agent.log" &
agent=$!
pids="$agent $server"
wait_for_worker "$dir/agent.log"
kill -TERM "$agent" "$server"
wait "$agent"
wait "$server"
pids=""
cat "$dir/server.log" "$dir/agent.log"
printf 'node-name: from-file\n' > "$dir/config.yaml"
K3S_NODE_NAME=from-env ./bin/k3s agent --config "$dir/config.yaml" --node-name from-cli --print-config
