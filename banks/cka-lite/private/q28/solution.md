```bash
kubectl -n {{.namespace}} scale deployment/{{.dep}} --replicas={{.replicas}}
```
