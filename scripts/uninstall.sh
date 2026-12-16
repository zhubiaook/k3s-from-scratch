#!/bin/sh
set -eu
root=/opt/k3s-course
unit=/etc/systemd/system/k3s-course.service
[ "$(id -u)" = 0 ]
[ ! -L "$root" ] && cmp "$root/package/k3s-course.service" "$unit" || exit 1
case "${1:-}" in --purge|"") ;; *) exit 2;; esac
systemctl disable --now k3s-course.service
if findmnt -rn -o TARGET | grep -Fq "$root/"; then
    echo "Active lab mounts / 实验挂载仍在使用" >&2
    exit 1
fi
rm -f "$unit"
systemctl daemon-reload
if [ "${1:-}" = --purge ]; then
    rm -rf "$root"
else
    rm -rf "$root/bin" "$root/runtime" "$root/scripts" "$root/tests" "$root/package" "$root/images"
    echo "State retained / 保留数据 $root/.local"
fi
