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
        scp bin/linux/etcd bin/linux/k3s bin/linux/kubectl bin/linux/flanneld bin/linux/kube-proxy "$LAB_HOST:$root/bin/"
        tar czf - scripts tests package LICENSE | remote 'tar xzf -'
        remote 'test -x bin/containerd || sh scripts/runtime.sh'
        remote 'test -x bin/helm || sh scripts/helm.sh'
        ;;
    topology) remote 'sh tests/topology.sh';;
    operations) remote 'sh tests/operations.sh';;
    ha) remote 'sh tests/ha.sh 3';;
    package) remote 'sh scripts/package.sh';;
    distribution) remote 'sh tests/distribution.sh';;
    verify) remote 'sh tests/verify.sh';;
    up|status|down)
        case "${SERVERS:-1},${AGENTS:-0}" in [123],[0-9]) ;; *) echo 'Use SERVERS=1..3 AGENTS=0..9 / 请设置 SERVERS=1..3 AGENTS=0..9' >&2;exit 2;; esac
        remote "sh scripts/cluster.sh $1 ${SERVERS:-1} ${AGENTS:-0}"
        ;;
    *) exit 2;;
esac
