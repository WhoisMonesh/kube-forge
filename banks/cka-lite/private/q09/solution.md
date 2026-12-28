```bash
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create quota {{.quota}} --hard=pods={{.pods}} --dry-run=client -o yaml | kubectl apply -f -
```
