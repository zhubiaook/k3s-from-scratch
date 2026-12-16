set -eu
k() { ./bin/k3s kubectl "$@"; }
k wait --for=create node/blue --timeout=90s
k wait --for=condition=Ready node/blue --timeout=90s
k get nodes -o wide
k create -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: remote-web
  labels: {app: remote-web}
spec:
  nodeName: blue
  terminationGracePeriodSeconds: 1
  automountServiceAccountToken: false
  containers:
    - name: nginx
      image: docker.io/library/nginx:1.27-alpine
      imagePullPolicy: Never
---
apiVersion: v1
kind: Pod
metadata:
  name: local-client
  labels: {app: local-client}
spec:
  nodeName: local
  terminationGracePeriodSeconds: 1
  automountServiceAccountToken: false
  containers:
    - name: client
      image: docker.io/library/nginx:1.27-alpine
      command: ["/bin/sh", "-c", "sleep 600"]
      imagePullPolicy: Never
YAML
k wait --for=condition=Ready pod/remote-web pod/local-client --timeout=90s
k get pods -o wide
target=$(k get pod remote-web -o jsonpath='{.status.podIP}')
ip route get "$target"
k exec local-client -- wget -T 5 -qO- "http://$target/" | grep 'Welcome to nginx!'
echo cross-node-http=ok
sh scripts/policy.sh "$target"
k delete pod local-client remote-web --timeout=45s
