```bash
# 1. Diagnose live cluster state
kubectl get crd backupschedules.{{.group}} -o yaml

# 2. Fix live resource directly
kubectl delete crd backupschedules.{{.group}} --ignore-not-found
printf '%s\n' '{"apiVersion":"apiextensions.k8s.io/v1","kind":"CustomResourceDefinition","metadata":{"name":"backupschedules.{{.group}}"},"spec":{"group":"{{.group}}","scope":"Namespaced","names":{"plural":"backupschedules","singular":"backupschedule","kind":"BackupSchedule"},"versions":[{"name":"v1","served":true,"storage":true,"schema":{"openAPIV3Schema":{"type":"object","properties":{"spec":{"type":"object","properties":{"cron":{"type":"string"},"retention":{"type":"integer"}}}}}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get crd backupschedules.{{.group}} -o jsonpath='{.spec.scope}{"\n"}'
```

**Root cause & fix:** `CustomResourceDefinition/backupschedules.{{.group}}` was registered with `Cluster` scope. Recreating it as `Namespaced` isolates backup schedules per namespace.
