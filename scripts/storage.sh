set -eu
k() { ./bin/kubectl "$@"; }
k -n kube-system rollout status deploy/local-path-provisioner --timeout=90s
k create -f - <<'YAML'
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: notebook}
spec:
  storageClassName: local-path
  accessModes: [ReadWriteOnce]
  resources:
    requests: {storage: 16Mi}
YAML
for name in writer reader; do
    k create -f - <<YAML
apiVersion: v1
kind: Pod
metadata: {name: $name}
spec:
  terminationGracePeriodSeconds: 1
  containers:
  - name: shell
    image: docker.io/library/nginx:1.27-alpine
    imagePullPolicy: Never
    command: ["sleep", "300"]
    volumeMounts:
    - {name: data, mountPath: /data}
  volumes:
  - name: data
    persistentVolumeClaim: {claimName: notebook}
YAML
    if ! k wait --for=condition=Ready pod/$name --timeout=100s; then
        k describe pvc notebook >&2
        k -n kube-system logs deploy/local-path-provisioner --tail=20 >&2
        exit 1
    fi
    if [ "$name" = writer ]; then
        k exec writer -- sh -c 'echo persisted > /data/note'
    else
        k exec reader -- cat /data/note | grep -qx persisted
    fi
    k delete pod "$name" --timeout=30s
done
pv=$(k get pvc notebook -o jsonpath='{.spec.volumeName}')
k delete pvc notebook --timeout=60s
k wait --for=delete "pv/$pv" --timeout=90s
echo storage=ok
