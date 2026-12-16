#!/bin/sh
set -eu
while read -r image; do
    sh scripts/cache-image.sh "$image" </dev/null
done <scripts/images.txt
