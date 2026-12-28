```bash
# 1. Inspect current emptyDir sizeLimit
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.volumes[0].emptyDir.sizeLimit}{"\n"}'

# 2. Cap emptyDir sizeLimit at 64Mi and recreate the immutable Pod
sed -i.bak 's/sizeLimit: 10Gi/sizeLimit: 64Mi/' /opt/course/cka-q66-emptydir.yaml && rm -f /opt/course/cka-q66-emptydir.yaml.bak
kubectl replace --force -f /opt/course/cka-q66-emptydir.yaml

# 3. Verify updated sizeLimit
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.volumes[0].emptyDir.sizeLimit}{"\n"}'
```

**Root cause & fix:** Allowing a `10Gi` `emptyDir` exposed worker nodes to ephemeral disk exhaustion. Capping `sizeLimit` at `64Mi` and recreating the Pod protects node stability.
