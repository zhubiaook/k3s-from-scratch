#!/bin/sh
# Use a temporary single-node cluster for focused component checks.
set -eu
case "$1" in
    ingress|lb|metrics) ;;
    *) exit 2;;
esac
. scripts/network.sh
for dev in coursebr flannel.1 course0; do
    if ip link show "$dev" >/dev/null 2>&1; then exit 1; fi
done
if iptables -t nat -nL KUBE-SERVICES >/dev/null 2>&1; then exit 1; fi
dir=$(mktemp -d)
export KUBECONFIG="$dir/admin.kubeconfig"
forwarding=$(cat /proc/sys/net/ipv4/ip_forward)
course_network_up
K3S_FLANNEL_IFACE=coursebr ./bin/k3s server --listen 172.27.222.1:0 --node-ip 172.27.222.1 --data-dir "$dir" >"$dir/server.log" &
server=$!
cleanup() {
    ./bin/kubectl get pods -A -o wide || true
    timeout 80 sh scripts/stop-addons.sh "$dir" || true
    kill "$server" 2>/dev/null || true
    wait "$server" || true
    ./bin/kube-proxy --cleanup >/dev/null 2>&1 || true
    for dev in coursebr flannel.1 course0; do ip link delete "$dev" 2>/dev/null || true; done
    sysctl -q -w "net.ipv4.ip_forward=$forwarding"
    if ! findmnt -rn -o TARGET | grep -Fq "$dir/"; then rm -rf "$dir"; else echo "Active lab mounts, keeping $dir" >&2; fi
}
trap cleanup EXIT
for i in $(seq 150); do
    kill -0 "$server"
    if grep -qx 'ready control=deploy' "$dir/server.log"; then
        sh "scripts/$1.sh"
        exit
    fi
    sleep 1
done
exit 1
