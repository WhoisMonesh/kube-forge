```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'

# 2. Export live Pod manifest, update securityContext in place, and replace the immutable Pod
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml > /tmp/pod.yaml
sed -i.bak -e 's/runAsNonRoot: false/runAsNonRoot: true/' -e 's/runAsUser: 0/runAsUser: {{.uid}}/' /tmp/pod.yaml && rm -f /tmp/pod.yaml.bak
kubectl replace --force --grace-period=0 -f /tmp/pod.yaml

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext.runAsNonRoot} {.spec.securityContext.runAsUser}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` executed as root (`runAsUser: 0`). Replacing it with `runAsNonRoot: true` and `runAsUser: {{.uid}}` enforces non-root execution.
