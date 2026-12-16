#!/bin/sh
set -eu
. scripts/network.sh
umask 077
dir=$PWD/.local/k3s
state=$PWD/.local/lab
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
    timeout 70 sh scripts/stop-addons.sh "$dir" || true
    for i in $(cat "$state/agents"); do
        systemctl stop "k3s-course-agent$i" || true
        course_node_down "course$i"
        systemctl stop "course$i.slice" || true
    done
    systemctl stop k3s-course-local || true
    if [ -d "$dir/retired" ]; then mv "$dir/retired" "$dir/manifests"; fi
    bin/kube-proxy --cleanup >/dev/null 2>&1 || true
    for dev in course0 flannel.1 coursebr; do ip link delete "$dev" 2>/dev/null || true; done
    sysctl -q -w "net.ipv4.ip_forward=$(cat "$state/forwarding")"
    rm -f "$state/agents" "$state/forwarding"
    rmdir "$state"
}
case $1 in
up)
    [ "$2" = 1 ] || exit 2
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
    unit local --setenv=K3S_FLANNEL_IFACE=coursebr "$PWD/bin/k3s" server --node-ip 172.27.222.1 --listen 172.27.222.1:6443
    ready local
    for i in $(seq "$3"); do
        addr=172.27.222.$((i+1))
        [ ! -e "/run/netns/course$i" ]
        echo "$i" >> "$state/agents"
        course_node_up "course$i" "$addr"
        systemctl start "course$i.slice"
        unit "agent$i" --setenv="K3S_CGROUP_ROOT=/course$i" /usr/bin/nsenter --net="/run/netns/course$i" /bin/sh -ec '
            export K3S_TOKEN="$(cat .local/k3s/token)"
            exec bin/k3s agent --ca-file .local/k3s/tls/ca.crt --server https://172.27.222.1:6443 --node-name "agent$1" --node-ip "$2" --data-dir ".local/agent$1"
        ' sh "$i" "$addr"
        ready "agent$i"
    done
    trap - EXIT
    ;;
status) k get nodes -o wide; k get pods -A -o wide;;
down) down;;
*) exit 2;;
esac
