# Accept valid tokens and reject invalid ones

## Warm-up

It lives at `<data-dir>/token` with mode 0600.

## Experiment

Add `{"Basic test",401}` to TestAuthentication. Only Bearer matches.

## Challenge

Call Secret twice on the same path with empty inputs. Require equal nonempty values, then pass a conflicting token and expect an error.

[← 08-token](../stages/08-token.md)
