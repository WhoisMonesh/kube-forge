```bash
# 1. Inspect current PriorityClass value
kubectl get priorityclass {{.pc}} -o yaml

# 2. Update value in place and replace the immutable PriorityClass
sed -i.bak 's/value: 500/value: {{.value}}/' /opt/course/cka-q10-priorityclass.yaml && rm -f /opt/course/cka-q10-priorityclass.yaml.bak
kubectl replace --force -f /opt/course/cka-q10-priorityclass.yaml

# 3. Verify updated priority value
kubectl get priorityclass {{.pc}} -o jsonpath='{.value}{"\n"}'
```

**Root cause & fix:** `PriorityClass/{{.pc}}` had `value: 500`, below production scheduling tiers. Because `value` is immutable, updating `/opt/course/cka-q10-priorityclass.yaml` and force-replacing the object applies `{{.value}}` without making it the global default.
