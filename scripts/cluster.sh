#!/bin/sh
set -eu
. scripts/network.sh
. scripts/ha.sh
umask 077
state=$PWD/.local/lab
servers=$2
if [ -f "$state/count" ]; then servers=$(cat "$state/count"); fi
dir=$PWD/.local/k3s
if [ "$servers" -gt 1 ]; then dir=$PWD/.local/ha$servers; fi
export KUBECONFIG=$dir/admin.kubeconfig
k() { bin/kubectl --request-timeout=10s "$@"; }
unit() {
    name=$1
    shift
    systemd-run --quiet --collect --unit="k3s-course-$name" --working-directory="$PWD" --setenv="PATH=$PWD/bin:$PATH" "$@"
}
ready() {
    for attempt in $(seq 120); do
        systemctl is-active -q "k3s-course-$1" || return 1
        if k get node "$1" >/dev/null 2>&1; then
            k wait --for=condition=Ready "node/$1" --timeout=90s
            return
        fi
        sleep 1
    done
    return 1
}
down() {
    [ -d "$state" ] || return 0
    timeout 70 sh scripts/stop-addons.sh "$dir" persistent || true
    for i in $(cat "$state/agents"); do
        systemctl stop "k3s-course-agent$i" || true
        course_node_down "course$i"
        systemctl stop "course$i.slice" || true
    done
    for index in $(cat "$state/servers"); do
        systemctl stop "k3s-course-server$index" || true
        course_node_down "control$index"
    done
    systemctl stop k3s-course-local || true
    if [ "$servers" -eq 2 ]; then systemctl stop k3s-course-database || true; fi
    if [ -d "$dir/retired" ]; then mv "$dir/retired" "$dir/manifests"; fi
    bin/kube-proxy --cleanup >/dev/null 2>&1 || true
    for dev in course0 flannel.1 coursebr; do ip link delete "$dev" 2>/dev/null || true; done
    sysctl -q -w "net.ipv4.ip_forward=$(cat "$state/forwarding")"
    rm -f "$state/servers" "$state/count" "$state/agents" "$state/forwarding"
    rmdir "$state"
}
case $1 in
up)
    [ "$2" = "$servers" ] || exit 2
    for dev in course0 flannel.1 coursebr; do
        if ip link show "$dev" >/dev/null 2>&1; then exit 1; fi
    done
    if iptables -t nat -nL KUBE-SERVICES >/dev/null 2>&1; then exit 1; fi
    mkdir -p "$dir"
    mkdir "$state"
    cat /proc/sys/net/ipv4/ip_forward > "$state/forwarding"
    : > "$state/agents"
    trap down EXIT
    course_network_up
    echo "$servers" > "$state/count"
    : > "$state/servers"
    if [ "$servers" -eq 3 ]; then
        embedded_up
    elif [ "$servers" -eq 2 ]; then
        external_up
    else
        unit local --setenv=K3S_FLANNEL_IFACE=coursebr "$PWD/bin/k3s" server --node-ip 172.27.222.1 --listen 172.27.222.1:6443
    fi
    ready local
    for i in $(seq "$3"); do
        addr=172.27.222.$((i+1))
        [ ! -e "/run/netns/course$i" ]
        echo "$i" >> "$state/agents"
        course_node_up "course$i" "$addr"
        systemctl start "course$i.slice"
        unit "agent$i" --setenv="K3S_CGROUP_ROOT=/course$i" /usr/bin/nsenter --net="/run/netns/course$i" /bin/sh -ec '
            export K3S_TOKEN="$(cat "$3/token")"
            exec bin/k3s agent --ca-file "$3/tls/ca.crt" --server https://172.27.222.1:6443 --node-name "agent$1" --node-ip "$2" --data-dir "$3/agent$1"
        ' sh "$i" "$addr" "$dir"
        ready "agent$i"
    done
    for attempt in $(seq 150); do
        if journalctl -u k3s-course-local -b --no-pager -o cat _SYSTEMD_INVOCATION_ID="$(systemctl show k3s-course-local -p InvocationID --value)" | grep -qx "ready control=deploy"; then break; fi
        systemctl is-active -q k3s-course-local
        sleep 1
    done
    k -n kube-system get deployment coredns
    trap - EXIT
    ;;
status) for index in $(cat "$state/servers"); do api_ready "server$index" "$dir/server$index"; echo "server$index ready"; done; k get nodes -o wide; k get pods -A -o wide;;
down) down;;
*) exit 2;;
esac
