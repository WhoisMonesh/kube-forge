```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.dep}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch deployment {{.dep}} -n {{.namespace}} --type=merge -p '{"spec":{"template":{"spec":{"topologySpreadConstraints":[{"maxSkew":1,"topologyKey":"kubernetes.io/hostname","whenUnsatisfiable":"ScheduleAnyway","labelSelector":{"matchLabels":{"app":"{{.dep}}"}}}],"containers":[{"name":"app","image":"nginx:1.27-alpine"}]}}}}'

# 3. Verify live outcome
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.topologySpreadConstraints[0].topologyKey}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` specified invalid topology key `wrong-key`. Patching it to `kubernetes.io/hostname` restores even pod spreading across nodes.
