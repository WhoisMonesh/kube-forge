```bash
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create sa {{.sa}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create role {{.role}} --verb=get --resource=configmaps --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create rolebinding {{.role}}-b --role={{.role}} --serviceaccount={{.namespace}}:{{.sa}} --dry-run=client -o yaml | kubectl apply -f -
```
