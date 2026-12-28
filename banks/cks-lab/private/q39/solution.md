```bash
# 1. Inspect current pod and container securityContexts
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext} | {.spec.containers[0].securityContext}{"\n"}'

# 2. Apply all three hardening controls and recreate the Pod
sed -i.bak   -e 's/runAsNonRoot: false/runAsNonRoot: true/'   -e 's/readOnlyRootFilesystem: false/readOnlyRootFilesystem: true/'   -e 's/allowPrivilegeEscalation: true/allowPrivilegeEscalation: false/'   /opt/course/cks-q39-payment.yaml && rm -f /opt/course/cks-q39-payment.yaml.bak
kubectl replace --force -f /opt/course/cks-q39-payment.yaml

# 3. Verify all three hardening controls
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext} | {.spec.containers[0].securityContext}{"\n"}'
```

**Root cause & fix:** All three foundational pod hardening flags were left permissive on a PCI payment workload. Enabling `runAsNonRoot`, `readOnlyRootFilesystem`, and disabling `allowPrivilegeEscalation` brings the pod into PCI compliance.
