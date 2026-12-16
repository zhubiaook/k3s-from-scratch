set -eu
dir=$1
export KUBECONFIG="$dir/admin.kubeconfig"
if [ -d "$dir/manifests" ]; then
    mv "$dir/manifests" "$dir/retired"
    ./bin/kubectl delete pod resolver --ignore-not-found --grace-period=1 --timeout=20s
    ./bin/kubectl -n kube-system delete deployment coredns --ignore-not-found --cascade=foreground --timeout=45s
fi
