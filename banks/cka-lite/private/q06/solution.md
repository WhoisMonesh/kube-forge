```bash
# 1. Diagnose live cluster state
kubectl get pvc {{.pvc}} -n {{.namespace}} -o yaml

# 2. Recreate unbound PVC with the required storage size (unbound PVC specs are immutable in Kubernetes)
kubectl delete pvc {{.pvc}} -n {{.namespace}} --ignore-not-found
printf '%s\n' '{"apiVersion":"v1","kind":"PersistentVolumeClaim","metadata":{"name":"{{.pvc}}","namespace":"{{.namespace}}","labels":{"app.kubernetes.io/component":"storage"}},"spec":{"accessModes":["ReadWriteOnce"],"resources":{"requests":{"storage":"{{.size}}"}}}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pvc {{.pvc}} -n {{.namespace}} -o jsonpath='{.spec.resources.requests.storage}{"\n"}'
```

**Root cause & fix:** `PersistentVolumeClaim/{{.pvc}}` was sized at `256Mi`, below workload demand. Because an unbound PVC's `spec.resources.requests.storage` is immutable in Kubernetes, recreating it requesting `{{.size}}` resolves the capacity shortfall.
