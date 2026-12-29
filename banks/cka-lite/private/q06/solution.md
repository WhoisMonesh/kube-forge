```bash
# 1. Diagnose live cluster state
kubectl get pvc {{.pvc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch pvc {{.pvc}} -n {{.namespace}} --type=merge -p '{"spec":{"resources":{"requests":{"storage":"{{.size}}"}}}}'

# 3. Verify live outcome
kubectl get pvc {{.pvc}} -n {{.namespace}} -o jsonpath='{.spec.resources.requests.storage}{"\n"}'
```

**Root cause & fix:** `PersistentVolumeClaim/{{.pvc}}` was sized at `256Mi`, below workload demand. Expanding its storage request live to `{{.size}}` resolves the capacity shortfall.
