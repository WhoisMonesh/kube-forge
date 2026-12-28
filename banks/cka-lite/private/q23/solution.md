```bash
# 1. Diagnose scheduling failure
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.nodeSelector}{"\n"}'

# 2. Replace impossible nodeSelector with kubernetes.io/os: linux and recreate the pod
sed -i.bak 's|hardware.kube-forge.io/accelerator: nonexistent-tpu-v9|kubernetes.io/os: linux|' /opt/course/cka-q23-nodesel.yaml && rm -f /opt/course/cka-q23-nodesel.yaml.bak
kubectl replace --force -f /opt/course/cka-q23-nodesel.yaml

# 3. Verify pod phase and selector
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.status.phase} {.spec.nodeSelector.kubernetes\.io/os}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` pinned a nonexistent hardware label (`hardware.kube-forge.io/accelerator: nonexistent-tpu-v9`), leaving it stuck `Pending`. Changing the selector to `kubernetes.io/os: linux` and recreating the Pod lets it schedule normally.
