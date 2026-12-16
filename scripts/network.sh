# A private bridge links independent Linux network namespaces on one lab host.
course_network_up() {
    ip link add coursebr type bridge
    ip addr add 172.27.222.1/24 dev coursebr
    ip link set coursebr up
}
course_node_up() {
    ns=$1
    addr=$2
    ip netns add "$ns"
    ip link add "v-$ns" type veth peer name eth0 netns "$ns"
    ip link set "v-$ns" master coursebr
    ip link set "v-$ns" up
    ip -n "$ns" link set lo up
    ip -n "$ns" addr add "$addr/24" dev eth0
    ip -n "$ns" link set eth0 up
    ip -n "$ns" route add default via 172.27.222.1
}
course_node_down() {
    ip netns delete "$1" 2>/dev/null || true
    ip link delete "v-$1" 2>/dev/null || true
}
