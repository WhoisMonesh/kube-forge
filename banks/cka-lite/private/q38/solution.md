```bash
# 1. Inspect current PDB protection
kubectl get pdb {{.pdb}} -n {{.namespace}} -o jsonpath='{.spec.minAvailable}{"\n"}'

# 2. Enforce minAvailable: 1 in place and re-apply
sed -i.bak 's/minAvailable: 0/minAvailable: 1/' /opt/course/cka-q38-pdb.yaml && rm -f /opt/course/cka-q38-pdb.yaml.bak
kubectl apply -f /opt/course/cka-q38-pdb.yaml

# 3. Verify updated PDB
kubectl get pdb {{.pdb}} -n {{.namespace}} -o jsonpath='{.spec.minAvailable}{"\n"}'
```

**Root cause & fix:** `PodDisruptionBudget/{{.pdb}}` had `minAvailable: 0`, offering zero disruption protection during node drains. Updating it to `minAvailable: 1` keeps at least one `app=web` replica online during voluntary evictions.
