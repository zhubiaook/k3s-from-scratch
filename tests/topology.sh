#!/bin/sh
set -eu
sh scripts/cluster.sh up 3 2
trap 'sh scripts/cluster.sh down 3 2' EXIT
sh scripts/cluster.sh status 3 2
export KUBECONFIG=$PWD/.local/ha3/admin.kubeconfig
bin/kubectl wait --for=condition=Ready node/agent1 node/agent2 node/local --timeout=90s
for deployment in coredns local-path-provisioner traefik metrics-server; do
    bin/kubectl -n kube-system rollout status "deployment/$deployment" --timeout=90s
done
# A newly joined node needs two CPU samples even after the API becomes ready.
for attempt in $(seq 30); do
    values=$(bin/kubectl top nodes --no-headers 2>/dev/null || true)
    if [ "$(printf '%s\n' "$values" | grep -Ec '^(agent1|agent2|local)[[:space:]]+[0-9]+m[[:space:]]')" -eq 3 ]; then
        printf '%s\n' "$values"
        echo topology=ok
        exit 0
    fi
    sleep 3
done
bin/kubectl -n kube-system logs deploy/metrics-server --tail=15 >&2
exit 1
