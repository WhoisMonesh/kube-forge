```bash
# 1. Inspect sidecar container name
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[1].name}{"\n"}'

# 2. Rename sidecar in place and recreate the immutable Pod
sed -i.bak 's/name: legacy-tailer/name: log-shipper/' /opt/course/cka-q59-sidecar.yaml && rm -f /opt/course/cka-q59-sidecar.yaml.bak
kubectl replace --force -f /opt/course/cka-q59-sidecar.yaml

# 3. Verify updated container list
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[*].name}{"\n"}'
```

**Root cause & fix:** The sidecar container retained the legacy name `legacy-tailer`, causing log scrapers looking for `log-shipper` to skip it. Renaming the container and recreating the Pod restores log shipping.
