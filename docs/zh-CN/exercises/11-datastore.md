# 用 Kine 和 SQLite 验证重启后数据仍在

## 基础

服务端使用 `<data-dir>/db/state.db`，演示结束时会移除临时目录。

## 进阶

将 Get 路径改为 /registry/other，返回零个键值对，断言失败。

## 挑战

写入 blue 后调用 `c.Put(ctx,"/registry/lab","green")` 并验证重启后得到 green。该键保持唯一。

[← 11-datastore](../stages/11-datastore.md)
