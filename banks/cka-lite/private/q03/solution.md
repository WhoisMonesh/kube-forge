```bash
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create deploy {{.app}} --image=nginx:1.27-alpine --replicas={{.replicas}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} rollout status deploy/{{.app}}
```
