```bash
kubectl -n {{.namespace}} create quota secrets-cap --hard=secrets=5
```
