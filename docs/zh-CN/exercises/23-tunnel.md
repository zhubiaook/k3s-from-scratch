# 验证服务端与节点代理之间的反向隧道

## 基础

访问路径为 /v1-k3s/connect，协议为 wss。

## 进阶

仅 blue 在线时用实验令牌访问 /v1-k3s/nodes/green/ping，预期 HTTP 503。

## 挑战

Ensure 成功后用另一随机值调用 Check，应得到错误且原密码仍可用。

[← 23-tunnel](../stages/23-tunnel.md)
