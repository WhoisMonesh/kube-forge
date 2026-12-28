```bash
# 1. Inspect current LimitRange defaults
kubectl describe limitrange default-limits -n {{.namespace}}

# 2. Update default memory limit in place and re-apply
sed -i.bak 's/^\(        memory: \)2Gi$/\1{{.mem}}/' /opt/course/cka-q33-limitrange.yaml && rm -f /opt/course/cka-q33-limitrange.yaml.bak
kubectl apply -f /opt/course/cka-q33-limitrange.yaml

# 3. Verify updated LimitRange
kubectl get limitrange default-limits -n {{.namespace}} -o jsonpath='{.spec.limits[0].default.memory}{"\n"}'
```

**Root cause & fix:** `LimitRange/default-limits` defaulted every container limit to `2Gi`. Lowering `default.memory` to `{{.mem}}` in `/opt/course/cka-q33-limitrange.yaml` and re-applying restores right-sized namespace defaults.
