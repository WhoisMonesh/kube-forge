```bash
kubectl -n {{.namespace}} create sa {{.sa}}
kubectl create clusterrole {{.sa}}-role --verb=list --resource=nodes
kubectl create clusterrolebinding {{.sa}}-bind --clusterrole={{.sa}}-role --serviceaccount={{.namespace}}:{{.sa}}
```
