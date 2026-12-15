# Architecture evolution

## 01-cli · Run server and agent commands


```mermaid
flowchart LR
    main --> NewApp
    NewApp --> server.Run
    NewApp --> agent.Run
```

A single executable must distinguish a control-plane host from a worker before it loads any cluster state. Follow the command name through the program.

## 02-architecture · Trace simulated control plane and node startup


```mermaid
flowchart LR
    server --> control.Server
    server --> agent.Run
    worker --> agent.Run
```

A single machine can both schedule and run a workload. Compare the component lists before deciding whether the two roles are mutually exclusive.
