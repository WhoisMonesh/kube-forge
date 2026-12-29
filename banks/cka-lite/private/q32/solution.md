```bash
# 1. Diagnose live cluster state
kubectl describe resourcequota obj-quota -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch resourcequota obj-quota -n {{.namespace}} --type=merge -p '{"spec":{"hard":{"services":"{{.maxSvc}}","secrets":"5"}}}'

# 3. Verify live outcome
kubectl get resourcequota obj-quota -n {{.namespace}} -o jsonpath='services={.spec.hard.services} secrets={.spec.hard.secrets}{"\n"}'
```

**Root cause & fix:** `ResourceQuota/obj-quota` permitted overly loose object counts (`services: "50"`). Patching `services` to `{{.maxSvc}}` and `secrets` to `5` tightens namespace limits.
