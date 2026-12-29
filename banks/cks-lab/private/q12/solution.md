```bash
# 1. Diagnose live cluster state
kubectl get namespace {{.namespace}} --show-labels

# 2. Fix live resource directly
kubectl label namespace {{.namespace}} pod-security.kubernetes.io/audit=restricted pod-security.kubernetes.io/warn=restricted --overwrite

# 3. Verify live outcome
kubectl get namespace {{.namespace}} -o jsonpath='audit={.metadata.labels.pod-security\.kubernetes\.io/audit} warn={.metadata.labels.pod-security\.kubernetes\.io/warn}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` audited/warned only at `baseline`. Raising both labels to `restricted` exposes policy violations safely before enforcement.
