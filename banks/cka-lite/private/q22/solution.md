```bash
# 1. Inspect current container memory request/limit
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].resources}{"\n"}'

# 2. Raise memory limit in place and re-apply
sed -i.bak 's/^\(              memory: \)32Mi$/\1128Mi/' /opt/course/cka-q22-mem.yaml && rm -f /opt/course/cka-q22-mem.yaml.bak
kubectl apply -f /opt/course/cka-q22-mem.yaml

# 3. Verify updated memory limit
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].resources.limits.memory}{"\n"}'
```

**Root cause & fix:** Container `app` was capped at `32Mi`, insufficient for runtime overhead and triggering `OOMKilled`. Raising `limits.memory` to `128Mi` in `/opt/course/cka-q22-mem.yaml` and re-applying prevents premature eviction.
