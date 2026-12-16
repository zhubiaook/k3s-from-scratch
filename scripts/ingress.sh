set -eu
k() { ./bin/kubectl "$@"; }
k -n kube-system rollout status deploy/traefik --timeout=90s
k run origin --image=docker.io/library/nginx:1.27-alpine --image-pull-policy=Never --restart=Never
k wait --for=condition=Ready pod/origin --timeout=60s
k expose pod origin --port=80
k create ingress classroom --class=traefik --rule='lesson.test/*=origin:80'
vip=$(k -n kube-system get service traefik -o jsonpath='{.spec.clusterIP}')
curl --noproxy '*' --retry 12 --retry-delay 1 --retry-all-errors --max-time 5 -fsS -H 'Host: lesson.test' "http://$vip/" | grep 'Welcome to nginx!'
test "$(curl --noproxy '*' --max-time 5 -s -o /dev/null -w '%{http_code}' -H 'Host: unknown.test' "http://$vip/")" = 404
echo ingress=ok
k delete ingress/classroom service/origin pod/origin --grace-period=1 --timeout=30s
