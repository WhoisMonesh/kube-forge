```bash
kubectl -n {{.namespace}} patch svc {{.svc}} --type=json -p='[{"op":"replace","path":"/spec/ports/0/targetPort","value":8080}]'
```
