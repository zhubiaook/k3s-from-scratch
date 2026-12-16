#!/bin/sh
# Validate each local branch from an isolated Git archive.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
prev=""
sed -n 's/^| `\(stage-[^`]*\)` .*/\1/p' docs/en/course.md >"$tmp/plan"
test "$(wc -l < "$tmp/plan")" -eq 37
while read -r ref; do
    if [ -n "$prev" ]; then git merge-base --is-ancestor "$prev" "$ref"; fi
    prev=$ref
    mkdir "$tmp/$ref"
    git archive "$ref" >"$tmp/src.tar"
    tar xf "$tmp/src.tar" -C "$tmp/$ref"
    (
        cd "$tmp/$ref"
        for lang in en zh-CN; do
            test -s "docs/$lang/stages/${ref#stage-}.md"
            test -s "docs/$lang/exercises/${ref#stage-}.md"
        done
        test -z "$(gofmt -l main.go pkg)"
        go vet ./...
        go test ./...
        go build -o "$tmp/k3s" .
        "$tmp/k3s" --help >/dev/null
    ) </dev/null
    echo "PASS $ref"
done <"$tmp/plan"
