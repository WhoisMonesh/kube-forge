```bash
kubectl -n {{.namespace}} create configmap {{.cm}} --from-literal=APP_MODE=prod
```
