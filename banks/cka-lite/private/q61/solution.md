```bash
kubectl -n {{.namespace}} autoscale deployment {{.dep}} --min=2 --max=6 --cpu=75%
```
