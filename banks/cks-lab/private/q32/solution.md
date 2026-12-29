```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl patch deployment {{.dep}} -n {{.namespace}} --type=merge -p '{"spec":{"template":{"spec":{"containers":[{"name":"app","securityContext":{"capabilities":{"drop":["ALL"]}}}]}}}}'

# 3. Verify live outcome
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].securityContext.capabilities.drop[0]}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` dropped only `MKNOD`, leaving broad Linux capabilities active. Patching `capabilities.drop` to `["ALL"]` minimizes attack surface.
