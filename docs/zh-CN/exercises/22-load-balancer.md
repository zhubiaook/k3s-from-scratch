# 观察节点代理切换服务端地址

## 基础

节点接收 `--server "https://127.0.0.1:1,$url"`。第二个地址为真实服务。

## 进阶

New 在首次探测前拒绝 http 地址，TestRejectPlaintext 覆盖此行为。

## 挑战

首个测试服务调用 `w.WriteHeader(503)`。即使 TCP 连接成功，也应选第二个。

[← 22-load-balancer](../stages/22-load-balancer.md)
