#!/bin/sh
set -eu
umask 077
root=/opt/k3s-course
unit=/etc/systemd/system/k3s-course.service
[ "$(id -u)" = 0 ]
[ ! -e "$root" ] && [ ! -L "$root" ] && [ ! -e "$unit" ] && [ ! -L "$unit" ] || {
    echo "Installation already exists / 安装路径已存在" >&2
    exit 1
}
case "${SERVERS:-1},${AGENTS:-0}" in [123],[0-9]) ;; *) exit 2;; esac
for cmd in nft ip iptables systemctl nsenter findmnt; do command -v "$cmd" >/dev/null; done
test -x bin/k3s
test -f package/k3s-course.service
mkdir -m 700 "$root"
cp -a bin images runtime scripts tests package LICENSE "$root/"
chown -R root:root "$root"
printf 'SERVERS=%s\nAGENTS=%s\n' "${SERVERS:-1}" "${AGENTS:-0}" > "$root/cluster.env"
install -m 644 package/k3s-course.service "$unit"
systemctl daemon-reload
systemctl enable --now k3s-course.service
