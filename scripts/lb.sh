set -eu
k() { ./bin/kubectl "$@"; }
k create deployment lb-backend --image=docker.io/library/nginx:1.27-alpine --dry-run=client -o yaml | sed 's/imagePullPolicy: IfNotPresent/imagePullPolicy: Never/' | k apply -f -
k rollout status deploy/lb-backend --timeout=80s
k expose deploy lb-backend --type=LoadBalancer --port=18088 --target-port=80
k wait --for='jsonpath={.status.loadBalancer.ingress[0].ip}' service/lb-backend --timeout=90s
ip=$(k get svc lb-backend -o jsonpath='{.status.loadBalancer.ingress[0].ip}')
uid=$(k get svc lb-backend -o jsonpath='{.metadata.uid}')
curl --noproxy '*' --retry 8 --retry-delay 1 --retry-all-errors --max-time 5 -fsS "http://$ip:18088/" | grep 'Welcome to nginx!'
k delete service/lb-backend --cascade=foreground --timeout=60s
k wait --for=delete "ds/svclb-$uid" --timeout=60s
k delete deployment/lb-backend --cascade=foreground --timeout=45s
echo servicelb=ok
