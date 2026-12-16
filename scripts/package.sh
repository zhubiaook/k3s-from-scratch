#!/bin/sh
set -eu
umask 077
mkdir -p dist
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
out=$tmp/k3s-course
mkdir -p "$out/bin" "$out/images"
for cmd in k3s kubectl kube-proxy flanneld etcd helm containerd containerd-shim-runc-v2 ctr runc; do
    test -x "bin/$cmd"
    cp -a "bin/$cmd" "$out/bin/"
done
cp -a runtime scripts tests package LICENSE "$out/"
cp -L images/*.tar "$out/images/"
file=k3s-course-linux-$(uname -m).tar.gz
tar czf "$tmp/$file" -C "$tmp" k3s-course
mv "$tmp/$file" dist/
(cd dist && sha256sum "$file" > "$file.sha256")
echo "dist/$file"
