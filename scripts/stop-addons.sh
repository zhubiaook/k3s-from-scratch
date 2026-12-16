set -eu
dir=$1
export KUBECONFIG="$dir/admin.kubeconfig"
if [ -d "$dir/manifests" ]; then
    mv "$dir/manifests" "$dir/retired"
    ./bin/kubectl delete apiservice v1beta1.metrics.k8s.io --ignore-not-found --timeout=15s
    if [ "${2:-demo}" = demo ]; then
    ./bin/kubectl delete service/lb-backend deployment/lb-backend --ignore-not-found --cascade=foreground --timeout=30s
    ./bin/kubectl delete pod origin resolver writer reader --ignore-not-found --grace-period=1 --timeout=20s
    fi
    ./bin/kubectl -n kube-system delete deployment metrics-server traefik coredns local-path-provisioner --ignore-not-found --cascade=foreground --timeout=45s
fi
