set -eu
if ip link show flannel.1 >/dev/null 2>&1 || ip link show course0 >/dev/null 2>&1; then echo "course0 already exists" >&2; exit 1; fi
if iptables -t nat -nL KUBE-SERVICES >/dev/null 2>&1; then echo "Existing Service rules" >&2; exit 1; fi
. scripts/network.sh
if ip link show coursebr >/dev/null 2>&1 || [ -e /run/netns/courseblue ];then echo 'Lab network in use' >&2;exit 1;fi
forwarding=$(cat /proc/sys/net/ipv4/ip_forward)
dir=$(mktemp -d)
pids=""
cleanup() {
    if [ -f "$dir/admin.kubeconfig" ] && [ -n "$pids" ]; then
        timeout 70 sh scripts/stop-addons.sh "$dir" || true
        timeout 30 ./bin/k3s kubectl --kubeconfig "$dir/admin.kubeconfig" delete pod remote-web local-client classroom --ignore-not-found --timeout=20s >/dev/null 2>&1 || true
    fi
    for pid in $pids; do kill "$pid" 2>/dev/null || true; wait "$pid" || true; done
    course_node_down courseblue
    systemctl stop courseblue.slice || true
    ip link delete coursebr 2>/dev/null || true
    ./bin/kube-proxy --cleanup >/dev/null 2>&1 || true
    ip link delete flannel.1 2>/dev/null || true
    ip link delete course0 type bridge 2>/dev/null || true
    sysctl -q -w "net.ipv4.ip_forward=$forwarding"
    if findmnt -rn -o TARGET | grep -Fq "$dir/"; then
        echo "Active lab mounts, keeping $dir" >&2
    else
        rm -rf "$dir"
    fi
}
trap cleanup EXIT
wait_for_worker() {
    tries=0
    until grep -q '^ready control=deploy' "$1"; do
        kill -0 "$server" || exit 1
        tries=$((tries+1))
        [ "$tries" -lt 2000 ] || { cat "$1"; exit 1; }
        sleep .05
    done
}
course_network_up
course_node_up courseblue 172.27.222.2
K3S_FLANNEL_IFACE=coursebr ./bin/k3s server --listen 172.27.222.1:0 --node-ip 172.27.222.1 --data-dir "$dir" > "$dir/server.log" &
server=$!
pids=$server
wait_for_worker "$dir/server.log"
if ps -o comm= --ppid "$server" | grep -Eq '^(kube-apiserver|kube-controller|kube-scheduler|kubelet|kube-proxy)'; then
    echo "Unexpected Kubernetes subprocess" >&2
    exit 1
fi
./bin/ctr --address "$dir/run/containerd.sock" --namespace k8s.io plugins ls | grep "io.containerd.grpc.v1.*cri.*ok"
./bin/ctr --address "$dir/run/containerd.sock" --namespace k8s.io images ls -q
cat "$dir/subnet.env"
ip -d link show flannel.1
ip route show dev flannel.1
curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 https://172.27.222.1:6444/readyz
echo
export KUBECONFIG="$dir/admin.kubeconfig"
./bin/kubectl -n kube-system get cm course-chart -o jsonpath="{.data.lesson}" | grep -qx helm
./bin/kubectl -n kube-system delete cm course-manifest
./bin/kubectl -n kube-system wait --for=create cm/course-manifest --timeout=30s
echo manifest-recreated=ok
./bin/k3s kubectl create configmap lesson --from-literal=color=blue
./bin/k3s kubectl get configmap lesson -o jsonpath="{.data.color}"
echo
./bin/k3s kubectl wait --for=create sa/default --timeout=60s
./bin/k3s kubectl wait --for=create node/local --timeout=60s
./bin/k3s kubectl wait --for=condition=Ready node/local --timeout=60s
./bin/k3s kubectl create -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: classroom
  labels: {app: classroom}
spec:
  automountServiceAccountToken: false
  terminationGracePeriodSeconds: 1
  containers:
    - name: witness
      image: docker.io/library/nginx:1.27-alpine
      imagePullPolicy: Never
      ports: [{containerPort: 80}]
YAML
if ! ./bin/k3s kubectl wait --for=condition=Ready pod/classroom --timeout=60s; then
    ./bin/k3s kubectl describe pod classroom >&2
    exit 1
fi
./bin/k3s kubectl get pod classroom -o jsonpath='{.status.containerStatuses[0].containerID}'
echo
podip=$(./bin/k3s kubectl get pod classroom -o jsonpath='{.status.podIP}')
echo "pod-ip=$podip"
curl --noproxy '*' --retry 5 --retry-connrefused -fsS --max-time 5 "http://$podip/" | grep 'Welcome to nginx!'
./bin/k3s kubectl expose pod classroom --port=80 --name=web
vip=$(./bin/k3s kubectl get service web -o jsonpath='{.spec.clusterIP}')
echo "service-ip=$vip"
curl --noproxy '*' --retry 10 --retry-all-errors --retry-delay 1 -fsS --max-time 3 "http://$vip/" | grep -q 'Welcome to nginx!'
echo "service-http=ok"
./bin/k3s kubectl delete service web
./bin/k3s kubectl delete pod classroom --timeout=45s
./bin/k3s kubectl create deployment rollout --image=docker.io/library/nginx:1.27-alpine --replicas=2
./bin/k3s kubectl rollout status deployment/rollout --timeout=90s
./bin/k3s kubectl expose deployment rollout --port=80
address=$(./bin/k3s kubectl get svc rollout -o jsonpath='{.spec.clusterIP}')
check_http() {
    curl --noproxy '*' -fsS --retry 10 --retry-all-errors --retry-delay 1 --max-time 3 "http://$address/" | grep -q 'Welcome to nginx!'
}
check_http
old=$(./bin/k3s kubectl get pods -l app=rollout -o jsonpath='{.items[0].metadata.name}')
./bin/k3s kubectl delete pod "$old" --timeout=45s
./bin/k3s kubectl wait --for=jsonpath='{.status.readyReplicas}'=2 deployment/rollout --timeout=90s
./bin/k3s kubectl get pods -l app=rollout -o name
check_http
./bin/k3s kubectl scale deployment rollout --replicas=1
./bin/k3s kubectl rollout status deployment/rollout --timeout=90s
check_http
echo "replacement-http=ok"
./bin/k3s kubectl delete service/rollout deployment/rollout --cascade=foreground --timeout=60s
url=$(sed -n "s/^supervisor=//p" "$dir/server.log")
curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 "$url/ping"
status=$(curl --cacert "$dir/tls/ca.crt" -sS --max-time 5 -o /dev/null -w '%{http_code}' -H 'Authorization: Bearer invalid' "$url/v1-k3s/config")
test "$status" = 401
export K3S_TOKEN="$(cat "$dir/token")"
curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 -H "Authorization: Bearer $K3S_TOKEN" "$url/v1-k3s/config"
systemctl start courseblue.slice
K3S_CGROUP_ROOT=/courseblue nsenter --net=/run/netns/courseblue ./bin/k3s agent --node-ip 172.27.222.2 --server "https://127.0.0.1:1,$url" --ca-file "$dir/tls/ca.crt" --node-name blue --data-dir "$dir/worker" > "$dir/agent.log" &
agent=$!
pids="$agent $server"
reply=$(curl --cacert "$dir/tls/ca.crt" -fsS --retry 10 --retry-delay 1 --retry-all-errors --max-time 5 -H "Authorization: Bearer $K3S_TOKEN" "$url/v1-k3s/nodes/blue/ping")
test "$reply" = blue
echo "reverse=$reply"
sh scripts/cross-node.sh
sh scripts/addons.sh
sh scripts/stop-addons.sh "$dir"
kill -TERM "$agent"
wait "$agent"
pids=$server
kill -TERM "$server"
wait "$server"
pids=""
cat "$dir/server.log" "$dir/agent.log"
printf 'node-name: from-file\n' > "$dir/config.yaml"
K3S_NODE_NAME=from-env ./bin/k3s agent --config "$dir/config.yaml" --node-name from-cli --print-config
