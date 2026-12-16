#!/bin/sh
set -eu
image=${TEST_IMAGE:-busybox:latest}
arch=$(docker image inspect "$image" --format '{{.Architecture}}')
mkdir -p bin
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go test -c -o bin/datastore.test ./pkg/cluster
docker run --pull=never --rm -i --network none --read-only --tmpfs /tmp:exec "$image" \
    sh -ec 'cat > /tmp/datastore.test; chmod 700 /tmp/datastore.test; exec /tmp/datastore.test -test.v -test.timeout=60s' <bin/datastore.test
