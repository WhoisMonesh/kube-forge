```bash
# 1. Inspect current PVC claimName and mountPath
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.volumes[0].persistentVolumeClaim.claimName} -> {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'

# 2. Fix mountPath and claimName in place and replace resources
sed -i.bak   -e 's|mountPath: /wrong-data|mountPath: /data|'   -e 's/claimName: wrong-pvc/claimName: {{.pvc}}/'   /opt/course/cka-q65-pvc-pod.yaml && rm -f /opt/course/cka-q65-pvc-pod.yaml.bak
kubectl replace --force -f /opt/course/cka-q65-pvc-pod.yaml

# 3. Verify claimName and mountPath
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.volumes[0].persistentVolumeClaim.claimName} -> {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` referenced `wrong-pvc` and mounted at `/wrong-data`. Fixing both fields to `{{.pvc}}` and `/data` and recreating the Pod restores persistent storage access.
