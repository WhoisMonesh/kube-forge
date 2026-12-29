```bash
# 1. Diagnose live cluster state
kubectl get namespace {{.namespace}} --show-labels

# 2. Fix live resource directly
kubectl label namespace {{.namespace}} pod-security.kubernetes.io/enforce=baseline pod-security.kubernetes.io/audit=restricted --overwrite

# 3. Verify live outcome
kubectl get namespace {{.namespace}} -o jsonpath='enforce={.metadata.labels.pod-security\.kubernetes\.io/enforce} audit={.metadata.labels.pod-security\.kubernetes\.io/audit}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` enforced `privileged` with `baseline` auditing. Tightening to `enforce=baseline` and `audit=restricted` establishes safe staged hardening.
