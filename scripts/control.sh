#!/bin/sh
# Only run in the private UTS namespace created by unshare.
set -eu
[ "$(readlink /proc/self/ns/uts)" != "$(readlink /proc/1/ns/uts)" ] || exit 2
hostname "$1"
shift
exec bin/k3s server "$@"
