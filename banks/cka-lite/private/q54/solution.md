```bash
# 1. Inspect current Job settings
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='{.spec.completions} / {.spec.parallelism}{"\n"}'

# 2. Update completions and parallelism in place and recreate the Job
sed -i.bak   -e 's/completions: 1/completions: {{.completions}}/'   -e 's/parallelism: 1/parallelism: 2/'   /opt/course/cka-q54-job.yaml && rm -f /opt/course/cka-q54-job.yaml.bak
kubectl replace --force -f /opt/course/cka-q54-job.yaml

# 3. Verify updated Job spec
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='{.spec.completions} / {.spec.parallelism}{"\n"}'
```

**Root cause & fix:** `Job/{{.job}}` was left at `completions: 1` and `parallelism: 1`. Because `completions` is immutable, updating the manifest and force-replacing the Job applies parallel execution cleanly.
