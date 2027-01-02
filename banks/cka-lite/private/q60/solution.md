```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].imagePullPolicy}{"\n"}'

# 2. Fix live resource directly
kubectl patch deployment {{.dep}} -n {{.namespace}} -p '{"spec":{"template":{"spec":{"containers":[{"name":"web","imagePullPolicy":"IfNotPresent"}]}}}}'

# 3. Verify live outcome
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].imagePullPolicy}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` used `imagePullPolicy: Always`, causing unnecessary registry pulls and rate-limit failures. Patching to `IfNotPresent` stabilizes rollouts.
