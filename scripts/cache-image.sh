#!/bin/sh
set -eu
: "${LAB_HOST:?Set LAB_HOST / 请设置 LAB_HOST}"
: "${1:?Pass an image reference / 请提供镜像地址}"
platform=${LAB_ARCH:-amd64}
dest=${LAB_ROOT:-/opt/k3s-from-scratch}
file=$(mktemp -d)
trap 'rm -rf "$file"' EXIT
name=$(printf '%s' "$1" | tr '/:' '_')
skopeo --override-os linux --override-arch "$platform" copy --retry-times 2 "docker://$1" "docker-archive:$file/$name.tar:$1"
ssh "$LAB_HOST" "mkdir -p '$dest/images'"
scp "$file/$name.tar" "$LAB_HOST:$dest/images/"
