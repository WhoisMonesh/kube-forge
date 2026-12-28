```bash
# 1. Inspect current runAsNonRoot setting
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.securityContext.runAsNonRoot}{"\n"}'

# 2. Enforce runAsNonRoot: true and re-apply
sed -i.bak 's/runAsNonRoot: false/runAsNonRoot: true/' /opt/course/cks-q35-nonroot.yaml && rm -f /opt/course/cks-q35-nonroot.yaml.bak
kubectl apply -f /opt/course/cks-q35-nonroot.yaml

# 3. Verify updated setting
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.securityContext.runAsNonRoot}{"\n"}'
```

**Root cause & fix:** Setting `runAsNonRoot: false` allows images to run as UID 0 by default. Enabling `runAsNonRoot: true` ensures kubelet rejects root container execution.
