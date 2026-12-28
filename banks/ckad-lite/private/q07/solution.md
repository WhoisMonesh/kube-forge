```bash
kubectl -n {{.namespace}} create cronjob {{.cron}} --image=busybox:1.37 --schedule="{{.schedule}}" --dry-run=client -o yaml -- echo ok | kubectl apply -f -
```
