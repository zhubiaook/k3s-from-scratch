# 04-configuration · 验证参数、环境变量和文件的配置优先级

上一阶段 · [`stage-03-lifecycle`](03-lifecycle.md) · 取消并发任务并优雅退出

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-04-configuration`。

## 为什么引入这一步

多台实验节点可共享一个 YAML 文件，并分别设置自己的身份。无需启动工作协程即可检查解析结果。

```mermaid
flowchart LR
    defaults --> YAML
    YAML --> environment
    environment --> flags
    flags --> validation
```

## 源码导读

[pkg/configfilearg/parser.go](../../../pkg/configfilearg/parser.go) · Load 先设置默认值并严格解析 YAML。urfave 已处理命令行覆盖环境变量的规则。IsSet 防止缺失的参数抹掉文件值。Print 仅输出指定字段。

## 动手实验

```sh
make build
cfg=$(mktemp)
echo 'node-name: file' > "$cfg"
K3S_NODE_NAME=env ./bin/k3s server --config "$cfg" --print-config
K3S_NODE_NAME=env ./bin/k3s server --config "$cfg" --node-name cli --print-config
rm "$cfg"
```

依次看到 node-name=env 和 node-name=cli。未设置 K3S_DATA_DIR 时数据目录保持默认值。

## 故障实验

```sh
./bin/k3s agent --node-name '' --print-config
```

显式空值会覆盖默认值并触发校验失败。拼错 YAML 键同样会阻止启动。

## 上游对照

[pkg/configfilearg/parser.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/configfilearg/parser.go) · 上游将配置转换成参数并支持增量配置目录。这里仅将一个显式指定的文件解析到结构体。

## 动手练习

### 基础

不编辑 YAML 更改数据目录。

提示 · 使用环境变量。

### 进阶

测试拼写错误。

提示 · 传入未知字段。

### 挑战

限制节点名长度。

提示 · 校验合并后的配置。

[参考答案](../exercises/04-configuration.md)

下一阶段 · [`stage-05-executor`](05-executor.md) · 按组件就绪状态控制启动顺序
