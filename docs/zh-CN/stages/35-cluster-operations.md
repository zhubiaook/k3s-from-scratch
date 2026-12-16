# 35-cluster-operations · 轮换证书和令牌并验证 Secret 加密

上一阶段 · [`stage-34-snapshot`](34-snapshot.md) · 从快照恢复集群状态

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-35-cluster-operations`。

## 为什么引入这一步

更换密钥影响后续写入。重写现有数据时必须保持可读性。另一个需求是轮换后旧加入令牌不再能认证。

```mermaid
flowchart LR
    OfflineRotation --> Restart
    Restart --> API
    API --> Rewrite --> Ciphertext
    Check --> Etcd
```

## 源码导读

[pkg/cli/operations/operations.go](../../../pkg/cli/operations/operations.go) · 停机时 operations certificate 在同一 CA 下更新服务凭据，token 替换加入令牌，rotate-key 将新 AES 密钥放到首位。重启加载配置。在线 rewrite 更新 Secret 注解以触发写入。

## 动手实验

```sh
make lab-setup
make test-operations
```

隔离测试检查旧令牌返回 401、新令牌返回 200 和 credentials-rotated=ok。两次检查 etcd 原始加密前缀，并在第二次轮换后读回原值。检查 encryption-rotated=ok。

## 故障实验

```sh
go test -v ./pkg/cli/operations -run TestRotateKeys
```

第一次原始检查遇到未加密 Secret 时预期失败。TestRotateKeys 检查密钥顺序和文件权限。迁移前安全备份密钥。

## 上游对照

[pkg/cli/secretsencrypt/secrets_encrypt.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/secretsencrypt/secrets_encrypt.go) · 实验采用离线轮换，保留旧密钥和 identity 读取回退，验证单服务端迁移。省略 CA 替换和上游分布式轮换协调。请保护数据目录和快照。

## 动手练习

### 基础

哪个凭据保持稳定？

提示 · 查看比较命令。

### 进阶

为什么保留旧密钥？

提示 · 查看提供程序列表。

### 挑战

设计多服务端迁移。

提示 · 考虑并发写入。

[参考答案](../exercises/35-cluster-operations.md)

下一阶段 · [`stage-36-distribution`](36-distribution.md) · 打包、安装、通过 systemd 运行、端到端验证并卸载
