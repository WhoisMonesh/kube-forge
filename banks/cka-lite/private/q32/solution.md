```bash
kubectl -n {{.namespace}} create quota team-quota --hard=pods={{.maxPods}}
```
