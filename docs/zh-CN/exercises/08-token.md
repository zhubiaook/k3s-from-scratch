# 接受有效令牌并拒绝无效令牌

## 基础

路径是 `<data-dir>/token`，权限为 0600。

## 进阶

给 TestAuthentication 增加 `{"Basic test",401}`，只有 Bearer 能匹配。

## 挑战

在同一路径两次传空令牌调用 Secret，断言结果非空且一致，再传冲突令牌并预期错误。

[← 08-token](../stages/08-token.md)
