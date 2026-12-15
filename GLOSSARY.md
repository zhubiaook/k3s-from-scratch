# K3s from Scratch / 从零实现 K3s

This course explores K3s through runnable stages, from overall architecture to individual components.

本课程通过一系列可运行的教学阶段，逐步讲解 K3s 的整体架构和各组件的实现。

## Language / 术语

**Stage / 教学阶段**

A self-contained lesson with an observable outcome. Each stage builds on prior knowledge to introduce a capability or explore an implementation in greater depth.

学习者可以独立运行并观察结果的一段完整课程。每个阶段在已有知识的基础上引入新的能力或深入一处实现细节。

**Server / 服务端**

A cluster member that provides control plane services. A **Server** can also perform the duties of an **Agent**.

提供控制平面服务的集群成员。**服务端**也可以承担**节点代理**的职责。

**Agent / 节点代理**

The part of a node responsible for joining the cluster and running workloads on that node.

负责使节点加入集群并在该节点上运行工作负载的角色。

**Executor / 执行器**

The part of the system responsible for starting and supervising cluster components on behalf of a **Server** or **Agent**.

代表**服务端**或**节点代理**启动并监管集群组件的角色。

**Supervisor / 集群管理服务**

The **Server** service through which nodes join the cluster and obtain the information needed to participate.

由**服务端**提供的服务，供节点加入集群并获取参与集群运行所需的信息。
