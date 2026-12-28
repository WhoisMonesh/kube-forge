```bash
kubectl -n {{.namespace}} delete pod {{.pod}} --force --grace-period=0
kubectl -n {{.namespace}} run {{.pod}} --image=busybox:1.37 --command -- sleep 3600
```
