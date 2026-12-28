```bash
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create sa {{.sa}} --dry-run=client -o yaml | kubectl apply -f -
kubectl create clusterrole {{.crole}} --verb=get,list,watch --resource=nodes --dry-run=client -o yaml | kubectl apply -f -
kubectl create clusterrolebinding {{.crole}}-binding --clusterrole={{.crole}} --serviceaccount={{.namespace}}:{{.sa}} --dry-run=client -o yaml | kubectl apply -f -
```
