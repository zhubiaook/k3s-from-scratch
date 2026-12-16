#!/bin/sh
set -eu
root=/opt/k3s-course
test ! -e "$root"
test ! -e /etc/systemd/system/k3s-course.service
archive=k3s-course-linux-$(uname -m).tar.gz
(cd dist && sha256sum -c "$archive.sha256")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tar xzf "dist/$archive" -C "$tmp"
cd "$tmp/k3s-course"
sh scripts/install.sh
trap 'sh scripts/uninstall.sh --purge; rm -rf "$tmp"' EXIT
systemctl is-active k3s-course.service
export KUBECONFIG="$root/.local/k3s/admin.kubeconfig"
"$root/bin/kubectl" -n kube-system rollout status deploy/coredns --timeout=100s
"$root/bin/kubectl" create configmap restart-proof --from-literal=stage=36
systemctl restart k3s-course.service
test "$("$root/bin/kubectl" get cm restart-proof -o jsonpath='{.data.stage}')" = 36
sh scripts/uninstall.sh --purge
trap 'rm -rf "$tmp"' EXIT
test ! -e "$root"
test ! -e /etc/systemd/system/k3s-course.service
echo distribution=ok
