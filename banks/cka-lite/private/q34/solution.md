```bash
# 1. Diagnose live cluster state
kubectl get namespace {{.namespace}} --show-labels

# 2. Fix live resource directly
kubectl label namespace {{.namespace}} env={{.env}} --overwrite

# 3. Verify live outcome
kubectl get namespace {{.namespace}} -o jsonpath='{.metadata.labels.env}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` carried placeholder label `env=unassigned`. Relabeling it live to `env={{.env}}` fixes selector targeting and billing attribution.
