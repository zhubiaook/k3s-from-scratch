#!/bin/sh
set -eu
. scripts/network.sh
. scripts/ha.sh
dir=$PWD/.local/ha3
[ ! -e /run/netns/recovery ]
tmp=$(mktemp -d)
key="before-$$"
a() { bin/kubectl --kubeconfig="$dir/admin.kubeconfig" --request-timeout=8s "$@"; }
cleanup() {
    systemctl stop k3s-course-recovery 2>/dev/null || true
    course_node_down recovery
    a delete configmap "$key" --ignore-not-found
    rm -rf "$tmp"
}
trap cleanup EXIT
a create configmap "$key" --from-literal=message=saved
bin/k3s etcd-snapshot --data-dir "$dir" --node-ip 172.27.222.1 save "$tmp/state.db"
a delete configmap "$key"
ip=172.27.222.104
course_node_up recovery "$ip"
prepare_server "$tmp/recovery" recovery "$ip"
bin/k3s etcd-snapshot --node-ip "$ip" --node-name recovery --data-dir "$tmp/recovery" restore "$tmp/state.db"
systemd-run --quiet --collect --unit=k3s-course-recovery --working-directory="$PWD" --setenv="PATH=$PWD/bin:$PATH" \
    /usr/bin/nsenter --net=/run/netns/recovery /usr/bin/unshare --uts /bin/sh scripts/control.sh recovery \
    --node-name recovery --node-ip "$ip" --listen "$ip:6443" --server-role control --data-dir "$tmp/recovery" --etcd-members "recovery=https://$ip:2380"
api_ready recovery "$tmp/recovery"
test "$(bin/kubectl --kubeconfig="$tmp/recovery/admin.kubeconfig" get configmap "$key" -o jsonpath='{.data.message}')" = saved
test -z "$(a get configmap "$key" --ignore-not-found -o name)"
echo snapshot-restored=ok
