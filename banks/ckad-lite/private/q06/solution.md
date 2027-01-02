```bash
# 1. Diagnose live cluster state
kubectl get job {{.job}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete job {{.job}} -n {{.namespace}} --ignore-not-found
printf '%s\n' '{"apiVersion":"batch/v1","kind":"Job","metadata":{"name":"{{.job}}","namespace":"{{.namespace}}","labels":{"app.kubernetes.io/component":"batch"}},"spec":{"completions":{{.completions}},"parallelism":1,"backoffLimit":3,"template":{"metadata":{"labels":{"job-name":"{{.job}}"}},"spec":{"restartPolicy":"Never","containers":[{"name":"calc","image":"busybox:1.37","command":["sh","-c","echo batch-complete && sleep 1"],"resources":{"requests":{"cpu":"25m","memory":"32Mi"},"limits":{"memory":"64Mi"}}}]}}}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='{.spec.completions}{"\n"}'
```

**Root cause & fix:** `Job/{{.job}}` was configured with `completions: 1`. Because Job completion counts are immutable, replacing the Job with `completions: {{.completions}}` executes all required batch runs.
