```bash
kubectl -n {{.namespace}} set resources deployment/{{.dep}} --limits=memory=128Mi
```
