# 验证参数、环境变量和文件的配置优先级

## 基础

执行 `K3S_DATA_DIR=.local/blue ./bin/k3s agent --print-config`，应显示 .local/blue。

## 进阶

在文件写入 `data-dirx: lab`。UnmarshalStrict 返回未知字段错误。

## 挑战

返回前添加 `if len(cfg.NodeName)>63 { return cfg,fmt.Errorf("node name too long") }`，分别从各输入源测试 63 和 64 字节。

[← 04-configuration](../stages/04-configuration.md)
