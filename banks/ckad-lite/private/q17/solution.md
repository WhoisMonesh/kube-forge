```bash
# 1. Diagnose: every Pod printed the same partition
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='{.spec.completionMode}{"\n"}'
kubectl logs -n {{.namespace}} job/{{.job}}

# 2. completionMode is immutable, so correct the manifest and recreate the Job
sed -i.bak 's/completionMode: NonIndexed/completionMode: Indexed/' /opt/course/ckad-q17-job.yaml && rm -f /opt/course/ckad-q17-job.yaml.bak
kubectl delete job {{.job}} -n {{.namespace}}
kubectl apply -f /opt/course/ckad-q17-job.yaml
kubectl wait --for=condition=complete job/{{.job}} -n {{.namespace}} --timeout=90s

# 3. Verify live outcome
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='{.status.completedIndexes}{"\n"}'
```

**Root cause & fix:** `Job/{{.job}}` ran in the default `NonIndexed` mode, where all Pods are interchangeable and `JOB_COMPLETION_INDEX` is never set, so each one fell back to partition `0`. The Job still counted four successful Pods and looked healthy. `completionMode: Indexed` gives every Pod its own index, and `.status.completedIndexes` shows which partitions are really done.
