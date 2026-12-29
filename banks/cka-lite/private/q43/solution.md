```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch service {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"type":"NodePort"}}'

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.type}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` remained `ClusterIP`. Patching `spec.type` to `NodePort` exposes it on cluster nodes.
