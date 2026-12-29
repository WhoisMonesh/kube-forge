```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.app}} -n {{.namespace}} -o wide

# 2. Fix live resource directly
kubectl scale deployment/{{.app}} -n {{.namespace}} --replicas={{.replicas}}

# 3. Verify live outcome
kubectl rollout status deployment/{{.app}} -n {{.namespace}}
kubectl get deployment {{.app}} -n {{.namespace}} -o jsonpath='{.spec.replicas}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.app}}` was under-scaled at 1 replica during peak demand. Scaling it live to `{{.replicas}}` restores required capacity.
