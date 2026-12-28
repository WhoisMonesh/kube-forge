```bash
# 1. Inspect current namespace labels and annotations
kubectl get namespace {{.namespace}} -o yaml

# 2. Update owner label and tier annotation in place
sed -i.bak   -e 's/owner: unknown/owner: {{.owner}}/'   -e 's/tier: sandbox/tier: core/'   /opt/course/cka-q41-ops-ns.yaml && rm -f /opt/course/cka-q41-ops-ns.yaml.bak
kubectl apply -f /opt/course/cka-q41-ops-ns.yaml

# 3. Verify updated metadata
kubectl get namespace {{.namespace}} -o jsonpath='{.metadata.labels.owner} / {.metadata.annotations.tier}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` carried placeholder `owner: unknown` and `tier: sandbox` metadata. Updating both fields in `/opt/course/cka-q41-ops-ns.yaml` and re-applying aligns CMDB governance records.
