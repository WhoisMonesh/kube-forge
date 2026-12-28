```bash
kubectl -n {{.namespace}} patch cronjob {{.cj}} -p '{"spec":{"suspend":false}}'
```
