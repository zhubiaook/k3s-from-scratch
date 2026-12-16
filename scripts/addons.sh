set -eu
k() { ./bin/kubectl "$@"; }
k -n kube-system rollout status deploy/coredns --timeout=90s
k run resolver --image=docker.io/library/nginx:1.27-alpine --image-pull-policy=Never --restart=Never --command -- sleep 300
k wait --for=condition=Ready pod/resolver --timeout=60s
api=$(k get svc kubernetes -o jsonpath='{.spec.clusterIP}')
k exec resolver -- nslookup kubernetes.default.svc.cluster.local | grep -F "Address: $api"
echo dns=ok
k delete pod resolver --grace-period=1 --timeout=30s
sh scripts/storage.sh
sh scripts/ingress.sh
sh scripts/lb.sh
sh scripts/metrics.sh
