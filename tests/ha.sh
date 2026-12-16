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
