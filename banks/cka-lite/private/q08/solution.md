```bash
kubectl -n {{.namespace}} autoscale deployment {{.deploy}} --min=1 --max={{.maxRep}} --cpu={{.cpuPct}}%
```
