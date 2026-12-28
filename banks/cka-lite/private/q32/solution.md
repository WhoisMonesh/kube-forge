```bash
kubectl -n {{.namespace}} create quota obj-quota --hard=services={{.maxSvc}},secrets=5
```
