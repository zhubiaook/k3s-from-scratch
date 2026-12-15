# 架构演进

## 01-cli · 运行 server 和 agent 命令


```mermaid
flowchart LR
    main --> NewApp
    NewApp --> server.Run
    NewApp --> agent.Run
```

同一个程序需要在读取集群状态前分辨控制平面主机和工作节点。试着跟踪命令名如何决定执行路径。
