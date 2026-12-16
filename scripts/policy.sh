set -eu
k() { ./bin/k3s kubectl "$@"; }
target=$1
k apply -f - <<'YAML'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: isolate}
spec:
  podSelector: {matchLabels: {app: remote-web}}
  policyTypes: [Ingress]
YAML
for i in $(seq 15); do
    if nft list table ip course_policy | grep -Fq "ip daddr $target counter"; then break; fi
    sleep 1
done
if k exec local-client -- wget -T 2 -qO- "http://$target/"; then exit 1; fi
nft list table ip course_policy | grep -F "ip daddr $target counter" | grep -E 'packets [1-9]'
echo policy-denied=ok
k apply -f - <<'YAML'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: permit}
spec:
  podSelector: {matchLabels: {app: remote-web}}
  policyTypes: [Ingress]
  ingress:
  - from:
    - podSelector: {matchLabels: {app: local-client}}
    ports:
    - {protocol: TCP, port: 80}
YAML
for i in $(seq 10); do
    if k exec local-client -- wget -T 2 -qO- "http://$target/" | grep -q 'Welcome to nginx!'; then
        k delete networkpolicy isolate permit
        echo policy-allowed=ok
        exit 0
    fi
    sleep 1
done
exit 1
