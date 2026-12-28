```bash
kubectl -n {{.namespace}} create secret generic {{.secret}} --from-literal={{.key}}=s3cr3t-value --dry-run=client -o yaml | kubectl apply -f -
```
