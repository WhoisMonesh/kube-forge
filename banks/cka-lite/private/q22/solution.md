```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].resources}{"\n"}'

# 2. Fix live resource directly
kubectl patch deployment {{.dep}} -n {{.namespace}} --type=merge -p '{"spec":{"template":{"spec":{"containers":[{"name":"app","resources":{"requests":{"cpu":"10m","memory":"32Mi"},"limits":{"memory":"128Mi"}}}]}}}}'

# 3. Verify live outcome
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].resources.limits.memory}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` suffered OOM kills under a `32Mi` memory limit. Raising `limits.memory` to `128Mi` on the live Deployment stabilizes the workload.
