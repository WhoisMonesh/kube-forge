```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} --show-labels

# 2. Fix live resource directly
kubectl label pod {{.pod}} -n {{.namespace}} tier={{.tier}} --overwrite

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.metadata.labels.tier}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` carried label `tier=unclassified`, breaking selectors and monitoring grouping. Relabeling it live to `tier={{.tier}}` fixes discovery.
