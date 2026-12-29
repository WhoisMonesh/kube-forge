```bash
# 1. Diagnose live cluster state
kubectl get namespace {{.namespace}} --show-labels

# 2. Fix live resource directly
kubectl label namespace {{.namespace}} pod-security.kubernetes.io/enforce=restricted --overwrite

# 3. Verify live outcome
kubectl get namespace {{.namespace}} -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/enforce}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` enforced `privileged` PSA. Relabeling `pod-security.kubernetes.io/enforce=restricted` blocks unsafe pods at admission time.
