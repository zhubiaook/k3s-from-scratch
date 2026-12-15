# Verify flag, environment and file precedence

## Warm-up

Run `K3S_DATA_DIR=.local/blue ./bin/k3s agent --print-config`. Expect .local/blue.

## Experiment

Put `data-dirx: lab` in the file. UnmarshalStrict returns an unknown field error.

## Challenge

Add `if len(cfg.NodeName)>63 { return cfg,fmt.Errorf("node name too long") }` before returning. Test 63 and 64 bytes for each input source.

[← 04-configuration](../stages/04-configuration.md)
