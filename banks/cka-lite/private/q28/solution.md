```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.dep}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl scale deployment/{{.dep}} -n {{.namespace}} --replicas={{.replicas}}

# 3. Verify live outcome
kubectl rollout status deployment/{{.dep}} -n {{.namespace}}
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.replicas}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` was accidentally scaled to `0` replicas. Scaling it live back to `{{.replicas}}` restores service availability.
