```bash
kubectl -n {{.namespace}} expose deployment backend --name={{.svc}} --port={{.port}} --target-port=8080 --type=ClusterIP
```
