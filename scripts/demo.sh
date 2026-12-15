set -eu
dir=$(mktemp -d)
pid=
cleanup() {
    if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" || true; fi
    rm -rf "$dir"
}
trap cleanup EXIT
for role in server agent; do
    ./bin/k3s "$role" > "$dir/$role" &
    pid=$!
    tries=0
    until grep -q 'mock node=kubelet' "$dir/$role"; do
        tries=$((tries+1))
        [ "$tries" -lt 100 ] || exit 1
        sleep .05
    done
    kill -TERM "$pid"
    wait "$pid"
    pid=
    cat "$dir/$role"
done
