set -eu
dir=$(mktemp -d)
pid=
cleanup() {
    if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" || true; fi
    rm -rf "$dir"
}
trap cleanup EXIT
for role in server agent; do
    ./bin/k3s "$role" --listen 127.0.0.1:0 --data-dir "$dir" > "$dir/$role" &
    pid=$!
    tries=0
    until grep -q 'mock node=kube-proxy' "$dir/$role"; do
        tries=$((tries+1))
        [ "$tries" -lt 100 ] || exit 1
        sleep .05
    done
    if [ "$role" = server ]; then
        url=$(sed -n "s/^supervisor=//p" "$dir/server")
        curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 "$url/ping"
        status=$(curl --cacert "$dir/tls/ca.crt" -sS --max-time 5 -o /dev/null -w '%{http_code}' -H 'Authorization: Bearer invalid' "$url/v1-k3s/config")
        test "$status" = 401
        curl --cacert "$dir/tls/ca.crt" -fsS --max-time 5 -H "Authorization: Bearer $(cat "$dir/token")" "$url/v1-k3s/config"
    fi
    kill -TERM "$pid"
    wait "$pid"
    pid=
    cat "$dir/$role"
done
printf 'node-name: from-file\n' > "$dir/config.yaml"
K3S_NODE_NAME=from-env ./bin/k3s agent --config "$dir/config.yaml" --node-name from-cli --print-config
