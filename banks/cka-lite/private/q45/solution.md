```bash
kubectl -n {{.namespace}} create service externalname {{.svc}} --external-name={{.target}}
```
