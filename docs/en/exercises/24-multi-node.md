# Join a second node and test cross-node Pod traffic

## Warm-up

remote-web is pinned with nodeName blue.

## Experiment

The target subnet routes through flannel.1 to the peer VTEP.

## Challenge

Run the client on blue, target local and inspect the route inside courseblue with nsenter.

[← 24-multi-node](../stages/24-multi-node.md)
