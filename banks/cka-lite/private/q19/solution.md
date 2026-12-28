```bash
# 1. Inspect the failing command in pod spec and manifest
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].command}{"\n"}'

# 2. Surgically replace only the broken binary path and recreate the pod
sed -i.bak 's|/bin/nonexistent_cmd|/bin/sh|' /opt/course/cka-q19-loop-pod.yaml && rm -f /opt/course/cka-q19-loop-pod.yaml.bak
kubectl replace --force -f /opt/course/cka-q19-loop-pod.yaml

# 3. Verify command and pod phase
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.status.phase} {.spec.containers[0].command[0]}{"\n"}'
```

**Root cause & fix:** The container command invoked a nonexistent executable (`/bin/nonexistent_cmd`), causing container startup failures (`CrashLoopBackOff`). Replacing only that binary path with `/bin/sh` and force-replacing the Pod restores normal execution.
