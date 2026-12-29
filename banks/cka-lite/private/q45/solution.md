```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch service {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"type":"ExternalName","externalName":"{{.target}}"}}'

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.externalName}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` pointed to retired host `legacy.invalid.example`. Patching `externalName` to `{{.target}}` restores DNS aliasing.
