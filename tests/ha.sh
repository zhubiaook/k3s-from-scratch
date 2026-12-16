#!/bin/sh
set -eu
count=${1:-2}
dir=$PWD/.local/ha$count
sh scripts/cluster.sh up "$count" 0
trap 'sh scripts/cluster.sh down "$count" 0' EXIT
sh scripts/cluster.sh status "$count" 0
a() { bin/kubectl --kubeconfig="$dir/admin.kubeconfig" --request-timeout=8s "$@"; }
b() { bin/kubectl --kubeconfig="$dir/server2/admin.kubeconfig" --request-timeout=8s "$@"; }
key="shared-$$"
a create configmap "$key" --from-literal=owner=local
test "$(b get configmap "$key" -o jsonpath='{.data.owner}')" = local
b patch configmap "$key" --type merge -p '{"data":{"owner":"second"}}'
test "$(a get configmap "$key" -o jsonpath='{.data.owner}')" = second
a delete configmap "$key"
echo shared-datastore=ok
if [ "$count" = 3 ]; then
    c() { bin/kubectl --kubeconfig="$dir/server3/admin.kubeconfig" --request-timeout=10s "$@"; }
    resume() {
        for pid in $paused; do kill -CONT "$pid" 2>/dev/null || true; done
        paused=""
    }
    paused=""
    trap 'resume; sh scripts/cluster.sh down "$count" 0' EXIT
    pause() {
        pid=$(systemctl show "k3s-course-$1" -p MainPID --value)
        [ "$pid" -gt 1 ]
        paused="$paused $pid"
        kill -STOP "$pid"
    }
    pause server2
    sleep 4
    c create configmap "$key" --from-literal=owner=quorum
    test "$(a get configmap "$key" -o jsonpath='{.data.owner}')" = quorum
    echo failover=ok
    pause server3
    if a --request-timeout=4s patch configmap "$key" --type merge -p '{"data":{"owner":"minority"}}' 2>"$dir/minority.log"; then exit 1; fi
    grep -Ei 'timeout|deadline exceeded|timed out' "$dir/minority.log"
    echo minority-blocked=ok
    resume
    for i in $(seq 30); do
        if b get --raw=/readyz 2>/dev/null | grep -qx ok; then break; fi
        sleep 1
    done
    b delete configmap "$key"
    echo recovered=ok
fi
if [ "$count" = 3 ]; then sh tests/snapshot.sh; fi
