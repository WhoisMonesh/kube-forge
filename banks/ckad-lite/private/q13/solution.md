```bash
kubectl -n {{.namespace}} run {{.pod}} --image=nginx:1.27-alpine --labels=tier={{.tier}} --dry-run=client -o yaml | kubectl apply -f -
```
