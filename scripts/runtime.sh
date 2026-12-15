#!/bin/sh
set -eu
# Extract Ubuntu packages under the lab root without starting a system daemon.
mkdir -p downloads runtime bin images
(cd downloads && apt-get download containerd runc containernetworking-plugins)
for deb in downloads/*.deb; do dpkg-deb -x "$deb" runtime; done
for tool in containerd containerd-shim-runc-v2 ctr runc; do
    ln -sf "../runtime/usr/bin/$tool" "bin/$tool"
done
bin/containerd --version
