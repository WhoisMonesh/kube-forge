```bash
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create sa {{.sa}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create role {{.role}} --verb=get,list,watch --resource=pods --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create rolebinding {{.role}}-bind --role={{.role}} --serviceaccount={{.namespace}}:{{.sa}} --dry-run=client -o yaml | kubectl apply -f -
```
