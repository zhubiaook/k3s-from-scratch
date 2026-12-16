# 01-cli · 运行 server 和 agent 命令

上一阶段 · —

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-01-cli`。

## 为什么引入这一步

同一个程序需要在读取集群状态前分辨控制平面主机和工作节点。试着跟踪命令名如何决定执行路径。

```mermaid
flowchart LR
    main --> NewApp
    NewApp --> server.Run
    NewApp --> agent.Run
```

## 源码导读

[pkg/cli/cmds/app.go](../../../pkg/cli/cmds/app.go) · 从 main.go 开始。NewApp 将注入的两个函数绑定到 urfave 命令，RunContext 解析参数并选择一个处理函数。通过应用的 Writer 输出，测试就能捕获结果而无需替换标准输出。

## 动手实验

```sh
make build
./bin/k3s --help
make demo
```

依次看到 role=server 和 role=agent。两条命令都会立即返回，没有后台进程占用端口。

## 故障实验

```sh
./bin/k3s server --invalid
```

解析器在分发前拒绝未知参数。紧接着执行 `echo $?` 应看到非零退出码。

## 上游对照

[main.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/main.go) · 上游用 initExecutor 包装处理函数。等到需要监管组件时再引入该步骤。

## 动手练习

### 基础

只打印工作节点角色。

提示 · 使用 ARGS。

### 进阶

增加 worker 别名并检查输出。

提示 · 修改 agent 命令。

### 挑战

测试处理函数报错且不退出测试进程。

提示 · 直接调用 app.Run。

[参考答案](../exercises/01-cli.md)

下一阶段 · [`stage-02-architecture`](02-architecture.md) · 观察模拟控制平面与节点组件的启动过程
