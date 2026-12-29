```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl patch deployment {{.dep}} -n {{.namespace}} --type=merge -p '{"spec":{"template":{"spec":{"securityContext":{"runAsNonRoot":true}}}}}'

# 3. Verify live outcome
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.securityContext.runAsNonRoot}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` set `runAsNonRoot: false`, permitting root containers. Patching `runAsNonRoot: true` enforces non-root execution across all replicas.
