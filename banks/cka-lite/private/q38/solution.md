```bash
# 1. Diagnose live cluster state
kubectl get pdb {{.pdb}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch pdb {{.pdb}} -n {{.namespace}} --type=merge -p '{"spec":{"minAvailable":1}}'

# 3. Verify live outcome
kubectl get pdb {{.pdb}} -n {{.namespace}} -o jsonpath='{.spec.minAvailable}{"\n"}'
```

**Root cause & fix:** `PodDisruptionBudget/{{.pdb}}` had `minAvailable: 0`, allowing total eviction during node drains. Patching `minAvailable` to `1` preserves availability during voluntary disruptions.
