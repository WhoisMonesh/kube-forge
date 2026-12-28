```bash
# 1. Inspect staged CRD manifest and confirm it is absent from cluster
head -n 15 /opt/course/cka-q37-crd.yaml
kubectl get crd backupschedules.{{.group}} 2>&1 || true

# 2. Register the CRD in the cluster
kubectl apply -f /opt/course/cka-q37-crd.yaml

# 3. Verify registration
kubectl get crd backupschedules.{{.group}} -o jsonpath='{.metadata.name} ({.spec.scope}){"\n"}'
```

**Root cause & fix:** The `backupschedules.{{.group}}` CRD manifest was staged on disk but never applied to the API server. Applying `/opt/course/cka-q37-crd.yaml` registers the API group and unblocks the backup operator.
