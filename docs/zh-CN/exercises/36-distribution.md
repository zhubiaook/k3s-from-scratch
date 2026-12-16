# 打包、安装、通过 systemd 运行、端到端验证并卸载

## 基础

它解引用镜像缓存链接，归档内有实际镜像数据，不复制 .local。

## 进阶

ExecStart 调用 cluster.sh up，读取 cluster.env 中的 SERVERS 和 AGENTS。辅助脚本退出后服务仍显示活动。

## 挑战

更换二进制前备份状态、密钥、卷路径及拓扑。restart-proof 验证同版本状态持久性，不能证明跨版本兼容性。

[← 36-distribution](../stages/36-distribution.md)
