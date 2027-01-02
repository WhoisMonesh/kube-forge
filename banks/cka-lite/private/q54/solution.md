```bash
# 1. Diagnose live cluster state
kubectl get job {{.job}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete job {{.job}} -n {{.namespace}} --ignore-not-found
printf '%s\n' '{"apiVersion":"batch/v1","kind":"Job","metadata":{"name":"{{.job}}","namespace":"{{.namespace}}","labels":{"app":"{{.job}}"}},"spec":{"completions":{{.completions}},"parallelism":2,"template":{"metadata":{"labels":{"app":"{{.job}}"}},"spec":{"restartPolicy":"Never","containers":[{"name":"worker","image":"busybox:1.37","command":["sh","-c","echo processed"],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='p={.spec.parallelism} c={.spec.completions}{"\n"}'
```

**Root cause & fix:** `Job/{{.job}}` ran sequentially (`parallelism: 1`). Replacing the Job with `parallelism: 2` and `completions: {{.completions}}` enables parallel execution.
