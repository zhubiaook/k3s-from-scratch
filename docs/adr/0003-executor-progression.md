# Introduce execution modes progressively / 分步引入组件执行方式

We start with simulated components to expose startup dependencies, then run real Kubernetes components as child processes so learners can inspect each one. The final implementation embeds Kubernetes commands in Go to match K3s, accepting an extra integration step to keep early lessons independent of the Kubernetes build.

先模拟组件以展示启动依赖，再通过子进程运行真实 Kubernetes 组件，方便学习者逐一观察。最终像 K3s 一样在 Go 进程内嵌入 Kubernetes 命令。多一次集成工作，换来早期课程无需编译 Kubernetes 的便利。

Stage 21 runs Kubernetes as child processes. Stage 21a repeats the single-node workload with embedded Kubernetes commands to isolate the effect of changing execution modes. Remove superseded simulations from the default path and retain useful fakes only in tests.

第 21 阶段以子进程运行 Kubernetes。第 21a 阶段切换到进程内嵌入模式，重复同一单节点实验，以便单独观察执行方式的影响。真实组件接入后，从默认路径移除对应的模拟实现，仅在测试中保留有用的替身。
