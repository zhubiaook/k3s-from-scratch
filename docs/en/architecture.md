# Architecture evolution

## 01-cli · Run server and agent commands


```mermaid
flowchart LR
    main --> NewApp
    NewApp --> server.Run
    NewApp --> agent.Run
```

A single executable must distinguish a control-plane host from a worker before it loads any cluster state. Follow the command name through the program.
