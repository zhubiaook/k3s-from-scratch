# Query the API with kubectl and generated credentials

## Warm-up

While make run is active use `./bin/k3s kubectl --kubeconfig=.local/k3s/admin.kubeconfig get ns`.

## Experiment

Replace color=blue with color=green and update the grep in tests/verify.sh. Keep the node name unchanged.

## Challenge

With the lab kubeconfig create a ConfigMap, stop and restart make run and fetch the same object. Kine retains it in db/state.db.

[← 13-kubeconfig](../stages/13-kubeconfig.md)
