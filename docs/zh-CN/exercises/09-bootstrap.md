# 初始化并重新加载集群引导数据

## 基础

Pod 使用 10.42.0.0/16，Service 使用 10.43.0.0/16。

## 进阶

运行两次 `make demo`，不同临时目录产生不同标识。

## 挑战

将 `{` 写入 bootstrap.json，调用 Load 并断言有错且文件字节不变。

[← 09-bootstrap](../stages/09-bootstrap.md)
