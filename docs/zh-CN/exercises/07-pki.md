# 签发并验证 TLS 证书

## 基础

curl 指向 `tls/ca.crt`。ca.key 留在服务端。

## 进阶

调用 `ca.Server("supervisor","127.0.0.1","lab.test")` 并用相同根验证 lab.test。

## 挑战

在 VerifyOptions 设置 `CurrentTime: pair.Leaf.NotAfter.Add(time.Second)`。此时 CA 仍有效，可单独测试叶证书过期。

[← 07-pki](../stages/07-pki.md)
