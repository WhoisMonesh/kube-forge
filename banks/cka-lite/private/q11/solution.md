```bash
# 1. Inspect the staged CRD scope
grep -n "scope:" /opt/course/cka-q11-crd.yaml || true

# 2. Switch scope from Cluster to Namespaced and replace the CRD
sed -i.bak 's/scope: Cluster/scope: Namespaced/' /opt/course/cka-q11-crd.yaml && rm -f /opt/course/cka-q11-crd.yaml.bak
kubectl replace --force -f /opt/course/cka-q11-crd.yaml

# 3. Verify CRD scope
kubectl get crd {{.plural}}.{{.group}} -o jsonpath='{.spec.scope}{"\n"}'
```

**Root cause & fix:** `CustomResourceDefinition/{{.plural}}.{{.group}}` was set to `scope: Cluster`, preventing namespace-level RBAC isolation. Updating `spec.scope` to `Namespaced` in `/opt/course/cka-q11-crd.yaml` and replacing the CRD enables safe tenant usage.
