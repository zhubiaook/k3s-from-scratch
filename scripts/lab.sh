#!/bin/sh
set -eu
: "${LAB_HOST:?Set LAB_HOST / 请设置 LAB_HOST}"
root=${LAB_ROOT:-/opt/k3s-from-scratch}
case "$root" in /*) ;; *) exit 2;; esac
case "$root" in *[!a-zA-Z0-9_./-]*|*/../*|/|*/..) exit 2;; esac
remote() { ssh -o ConnectionAttempts=3 "$LAB_HOST" "set -e; cd '$root'; export PATH='$root/bin':\$PATH; $1"; }
case "$1" in
    setup)
        ssh "$LAB_HOST" "umask 077; mkdir -p '$root/bin'"
        scp bin/linux/k3s bin/linux/kubectl bin/linux/flanneld bin/linux/kube-proxy "$LAB_HOST:$root/bin/"
        tar czf - scripts tests | remote 'tar xzf -'
        remote 'test -x bin/containerd || sh scripts/runtime.sh'
        ;;
    verify) remote 'sh tests/verify.sh';;
    up)
        [ "${SERVERS:-1},${AGENTS:-0}" = "1,0" ] || { echo 'Single host only / 当前阶段只支持单机' >&2; exit 1; }
        remote "systemd-run --unit=k3s-course --collect --working-directory='$root' '$root/bin/k3s' server"
        ;;
    status) remote 'systemctl status k3s-course --no-pager';;
    down) remote 'systemctl stop k3s-course';;
    *) exit 2;;
esac
