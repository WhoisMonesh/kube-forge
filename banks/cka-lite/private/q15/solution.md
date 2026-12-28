```bash
kubectl -n {{.namespace}} delete pod {{.pod}} --ignore-not-found
kubectl -n {{.namespace}} run {{.pod}} --image={{.image}}
```
