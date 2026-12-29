```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'

# 2. Fix live resource directly
kubectl set image pod/{{.pod}} app=busybox:1.37 -n {{.namespace}}

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` used mutable tag `busybox:latest`. Pinning it live to `busybox:1.37` ensures deterministic deployments.
