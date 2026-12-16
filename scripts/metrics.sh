set -eu
k() { ./bin/kubectl "$@"; }
if ! k -n kube-system rollout status deploy/metrics-server --timeout=100s; then
    k -n kube-system logs deploy/metrics-server --tail=15 >&2
    exit 1
fi
k wait --for=condition=Available apiservice/v1beta1.metrics.k8s.io --timeout=75s
k top nodes
k top pods -n kube-system
k get --raw /apis/metrics.k8s.io/v1beta1/nodes/local | grep -q '"cpu"'
echo metrics=ok
