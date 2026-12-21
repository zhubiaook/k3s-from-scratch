# exercise-04

The recommend configuration precedence is 

```
Default → Config File → Environment → CLI Flags
```

But K3s is

```
Default → Environment → Config File → CLI Flags
```


## Exercise

```bash
make run ARGS='server -c config.yaml --node-name=k3s-01'
make run ARGS='agent -c config.yaml --node-name=k3s-01'
```
