```bash
kubectl -n {{.namespace}} patch svc {{.svc}} -p '{"spec":{"selector":{"app":"api-app"}}}'
```
