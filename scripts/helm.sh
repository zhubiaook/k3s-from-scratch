#!/bin/sh
set -eu
case $(uname -m) in
    x86_64) arch=amd64;;
    aarch64) arch=arm64;;
    *) exit 2;;
esac
name=helm-v3.19.0-linux-$arch.tar.gz
temp=$(mktemp -d)
trap 'rm -rf "$temp"' EXIT
(
    cd "$temp"
    curl -fsSLO "https://get.helm.sh/$name"
    curl -fsSLO "https://get.helm.sh/$name.sha256sum"
    sha256sum -c "$name.sha256sum"
    tar xzf "$name" "linux-$arch/helm"
)
install -m 755 "$temp/linux-$arch/helm" bin/helm
