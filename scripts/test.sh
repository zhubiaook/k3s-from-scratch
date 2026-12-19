#!/bin/bash
# Run all tests

# Exceptions to set -e (errexit)
# set -e instructs Bash to exit immediately when a command returns a non-zero exit status. However, Bash does not exit in the following situations.
# Exception	Example
# A command used as the condition of an if statement	if command; then ...; fi
# A command used as the condition of an elif statement	elif command; then ...
# A command used as the condition of a while loop	while command; do ...; done
# A command used as the condition of an until loop	until command; do ...; done
# Any command in an AND list (&&), except the final command	command1 && command2
# Any command in an OR list (\|\|), except the final command	command1 \|\| command2
# Any command in a pipeline, except the last command (subject to pipefail)	command1 \| command2
# A command whose exit status is inverted using !	! command
set -e

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"

cd "${ROOT_DIR}"

# Run go test quietly, print its output to stderr only on failure.
gotest() {
    local out status
    if out=$(go test "$@" 2>&1); then
        return 0
    else
        status=$?
        printf "%s\n" "$out" >&2
        return $status
    fi
}

gotest -failfast -race ./...
