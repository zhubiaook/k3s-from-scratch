# Shared helpers for single-host control plane labs.
prepare_server() {
    server_dir=$1
    server_name=$2
    server_ip=$3
    if [ "$server_dir" != "$dir" ]; then
        mkdir -p "$server_dir/tls/proxy" "$server_dir/tls/etcd"
        cp "$dir/token" "$dir/bootstrap.json" "$server_dir/"
        if [ -f "$dir/encryption.json" ]; then cp "$dir/encryption.json" "$server_dir/"; fi
        cp "$dir"/tls/ca.* "$dir/tls/service.key" "$server_dir/tls/"
        cp "$dir"/tls/proxy/ca.* "$server_dir/tls/proxy/"
        cp "$dir"/tls/etcd/ca.* "$server_dir/tls/etcd/"
    fi
    bin/k3s server --server-role init --data-dir "$server_dir" --node-name "$server_name" --node-ip "$server_ip"
}
api_ready() {
    for attempt in $(seq 120); do
        systemctl is-active -q "k3s-course-$1" || return 1
        if bin/kubectl --kubeconfig="$2/admin.kubeconfig" --request-timeout=2s get --raw=/readyz 2>/dev/null | grep -qx ok; then return 0; fi
        sleep 1
    done
    return 1
}
external_up() {
    prepare_server "$dir" local 172.27.222.1
    db=$dir/tls/etcd
    endpoint=https://172.27.222.1:2379
    unit database "$PWD/bin/etcd" --data-dir="$dir/external" --name=database \
        --listen-client-urls="$endpoint" --advertise-client-urls="$endpoint" \
        --cert-file="$db/member.crt" --key-file="$db/member.key" \
        --client-cert-auth --trusted-ca-file="$db/ca.crt" \
        --listen-peer-urls=http://127.0.0.1:2380 --initial-advertise-peer-urls=http://127.0.0.1:2380 --initial-cluster=database=http://127.0.0.1:2380
    curl -fsS --retry 10 --retry-delay 1 --retry-all-errors --max-time 4 --cacert "$db/ca.crt" --cert "$db/member.crt" --key "$db/member.key" "$endpoint/health"
    unit local --setenv=K3S_FLANNEL_IFACE=coursebr "$PWD/bin/k3s" server --node-ip 172.27.222.1 --listen 172.27.222.1:6443 --data-dir "$dir" --datastore-endpoint "$endpoint"
    api_ready local "$dir"
    for index in $(seq 2 "$servers"); do
        addr=172.27.222.$((100+index))
        other=$dir/server$index
        [ ! -e "/run/netns/control$index" ]
        echo "$index" >> "$state/servers"
        course_node_up "control$index" "$addr"
        prepare_server "$other" "server$index" "$addr"
        unit "server$index" /usr/bin/nsenter --net="/run/netns/control$index" /usr/bin/unshare --uts /bin/sh scripts/control.sh "server$index" \
            --node-name "server$index" --node-ip "$addr" --listen "$addr:6443" --server-role control --data-dir "$other" --datastore-endpoint "$endpoint"
        api_ready "server$index" "$other"
    done
}

members="local=https://172.27.222.1:2380,server2=https://172.27.222.102:2380,server3=https://172.27.222.103:2380"
start_peer() {
    index=$1
    addr=172.27.222.$((100+index))
    unit "server$index" /usr/bin/nsenter --net="/run/netns/control$index" /usr/bin/unshare --uts /bin/sh scripts/control.sh "server$index" \
        --node-name "server$index" --node-ip "$addr" --listen "$addr:6443" --server-role control --data-dir "$dir/server$index" --etcd-members "$members"
}
embedded_up() {
    prepare_server "$dir" local 172.27.222.1
    for index in 2 3; do
        addr=172.27.222.$((100+index))
        [ ! -e "/run/netns/control$index" ]
        echo "$index" >> "$state/servers"
        course_node_up "control$index" "$addr"
        prepare_server "$dir/server$index" "server$index" "$addr"
    done
    unit local --setenv=K3S_FLANNEL_IFACE=coursebr "$PWD/bin/k3s" server --node-ip 172.27.222.1 --listen 172.27.222.1:6443 --data-dir "$dir" --etcd-members "$members"
    start_peer 2
    start_peer 3
    api_ready local "$dir"
    api_ready server2 "$dir/server2"
    api_ready server3 "$dir/server3"
}
