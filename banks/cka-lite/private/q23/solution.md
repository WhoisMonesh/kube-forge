```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"nodeSelector":{"kubernetes.io/os":"linux"},"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.status.phase} {.spec.nodeSelector.kubernetes\.io/os}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` stayed `Pending` due to an unschedulable `nodeSelector` (`nonexistent-tpu-v9`). Replacing it with `kubernetes.io/os: linux` lets the scheduler place the pod immediately.
