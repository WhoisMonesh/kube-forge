```bash
kubectl -n {{.namespace}} create sa {{.sa}}
kubectl -n {{.namespace}} create role {{.sa}}-r --verb=get,list --resource=deployments.apps
kubectl -n {{.namespace}} create rolebinding {{.sa}}-rb --role={{.sa}}-r --serviceaccount={{.namespace}}:{{.sa}}
```
