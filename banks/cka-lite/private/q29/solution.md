```bash
kubectl -n {{.namespace}} create sa {{.sa}}
kubectl create clusterrole {{.sa}}-cr --verb=list --resource=persistentvolumes
kubectl create clusterrolebinding {{.sa}}-crb --clusterrole={{.sa}}-cr --serviceaccount={{.namespace}}:{{.sa}}
```
