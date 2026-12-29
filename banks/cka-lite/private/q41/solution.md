```bash
# 1. Diagnose live cluster state
kubectl get namespace {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl label namespace {{.namespace}} owner={{.owner}} --overwrite
kubectl annotate namespace {{.namespace}} tier=core --overwrite

# 3. Verify live outcome
kubectl get namespace {{.namespace}} -o jsonpath='owner={.metadata.labels.owner} tier={.metadata.annotations.tier}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` carried placeholder metadata (`owner=unknown`, `tier=sandbox`). Updating label `owner={{.owner}}` and annotation `tier=core` satisfies governance checks.
