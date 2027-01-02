```bash
# 1. Diagnose live cluster state
kubectl get priorityclass {{.pc}} -o yaml

# 2. Fix live resource directly
kubectl delete priorityclass {{.pc}} --ignore-not-found
printf '%s\n' '{"apiVersion":"scheduling.k8s.io/v1","kind":"PriorityClass","metadata":{"name":"{{.pc}}","labels":{"scheduling.kube-forge.io/tier":"critical"}},"value":{{.value}},"globalDefault":false,"preemptionPolicy":"PreemptLowerPriority","description":"Priority class for mission-critical cluster workloads."}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get priorityclass {{.pc}} -o jsonpath='{.value}{"\n"}'
```

**Root cause & fix:** `PriorityClass/{{.pc}}` carried value `500` (immutable in Kubernetes). Recreating it with value `{{.value}}` gives critical workloads proper scheduling priority.
