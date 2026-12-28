```bash
kubectl -n {{.namespace}} patch deployment {{.dep}} -p '{"spec":{"strategy":{"type":"RollingUpdate"}}}'
```
