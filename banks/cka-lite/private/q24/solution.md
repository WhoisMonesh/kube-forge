```bash
# 1. Inspect current liveness probe path
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].livenessProbe.httpGet.path}{"\n"}'

# 2. Fix probe path in place and recreate the pod
sed -i.bak 's|path: /wrong-healthz-endpoint|path: /|' /opt/course/cka-q24-probe.yaml && rm -f /opt/course/cka-q24-probe.yaml.bak
kubectl replace --force -f /opt/course/cka-q24-probe.yaml

# 3. Verify updated probe path
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].livenessProbe.httpGet.path}{"\n"}'
```

**Root cause & fix:** The liveness probe requested `/wrong-healthz-endpoint`, which returns HTTP 404 on stock nginx and triggers kubelet restarts. Updating the path to `/` and recreating the Pod stabilizes health checks.
