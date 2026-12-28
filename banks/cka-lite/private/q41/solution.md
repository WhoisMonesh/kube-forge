```bash
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl label ns {{.namespace}} owner={{.owner}} --overwrite
kubectl annotate ns {{.namespace}} tier=core --overwrite
```
