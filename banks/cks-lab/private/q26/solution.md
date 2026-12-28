```bash
# 1. Inspect current PSA labels
kubectl get namespace {{.namespace}} --show-labels

# 2. Enforce baseline and audit restricted in place
sed -i.bak   -e 's/enforce: privileged/enforce: baseline/'   -e 's/audit: baseline/audit: restricted/'   /opt/course/cks-q26-psa-bs.yaml && rm -f /opt/course/cks-q26-psa-bs.yaml.bak
kubectl apply -f /opt/course/cks-q26-psa-bs.yaml

# 3. Verify PSA labels
kubectl get namespace {{.namespace}} -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/enforce} / {.metadata.labels.pod-security\.kubernetes\.io/audit}{"\n"}'
```

**Root cause & fix:** Allowing `privileged` enforcement and `baseline` auditing left gaps in admission protection and visibility. Moving to `enforce: baseline` with `audit: restricted` blocks privileged pods while auditing stricter violations.
