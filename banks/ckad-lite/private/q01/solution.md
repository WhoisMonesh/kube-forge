```bash
kubectl -n {{.namespace}} create configmap {{.configmap}} --from-literal={{.envKey}}={{.envVal}} --dry-run=client -o yaml | kubectl apply -f -
```
