```bash
# 1. Inspect current namespace labels
kubectl get namespace {{.namespace}} --show-labels

# 2. Update the environment label in place and re-apply
sed -i.bak 's/env: unassigned/env: {{.env}}/' /opt/course/cka-q34-ns.yaml && rm -f /opt/course/cka-q34-ns.yaml.bak
kubectl apply -f /opt/course/cka-q34-ns.yaml

# 3. Verify updated label
kubectl get namespace {{.namespace}} -o jsonpath='{.metadata.labels.env}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` retained the placeholder `env: unassigned` label. Updating it to `env: {{.env}}` and re-applying brings the namespace into tagging compliance.
