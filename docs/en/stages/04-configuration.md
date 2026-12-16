# 04-configuration · Verify flag, environment and file precedence

Previous · [`stage-03-lifecycle`](03-lifecycle.md) · Cancel concurrent tasks and shut down cleanly

Use Go 1.26.12+ and Make. Check out `stage-04-configuration`.

## Why this change matters

A lab can share a YAML file and give each node its own identity. Inspect the resolved values without starting any workers.

```mermaid
flowchart LR
    defaults --> YAML
    YAML --> environment
    environment --> flags
    flags --> validation
```

## Follow the code

[pkg/configfilearg/parser.go](../../../pkg/configfilearg/parser.go) · Load starts with defaults, then decodes strict YAML. urfave already resolves explicit flags over environment variables. IsSet prevents an omitted option from erasing the file value. Print exposes only named fields.

## Run and observe

```sh
make build
cfg=$(mktemp)
echo 'node-name: file' > "$cfg"
K3S_NODE_NAME=env ./bin/k3s server --config "$cfg" --print-config
K3S_NODE_NAME=env ./bin/k3s server --config "$cfg" --node-name cli --print-config
rm "$cfg"
```

Expect node-name=env, then node-name=cli. The data directory retains its default unless K3S_DATA_DIR is set.

## Failure experiment

```sh
./bin/k3s agent --node-name '' --print-config
```

An explicitly empty value overrides the default and fails validation. A misspelled YAML key also fails at startup.

## Compare with upstream

[pkg/configfilearg/parser.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/configfilearg/parser.go) · Upstream converts config into arguments and supports drop-ins. This parser reads one explicit file into a typed struct.

## Exercises

### Warm-up

Change state directory without editing YAML.

Hint · Use the environment.

### Experiment

Test a spelling mistake.

Hint · Pass an unknown field.

### Challenge

Validate node names against a length limit.

Hint · Check the merged result.

[Reference answers](../exercises/04-configuration.md)

Next · [`stage-05-executor`](05-executor.md) · Gate startup on component readiness
