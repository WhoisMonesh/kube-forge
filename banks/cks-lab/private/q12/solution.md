```bash
# 1. Inspect current PSA migration labels
kubectl get namespace {{.namespace}} --show-labels

# 2. Raise warn and audit labels to restricted in place and re-apply
sed -i.bak   -e 's/warn: baseline/warn: restricted/'   -e 's/audit: baseline/audit: restricted/'   /opt/course/cks-q12-psa-migrate.yaml && rm -f /opt/course/cks-q12-psa-migrate.yaml.bak
kubectl apply -f /opt/course/cks-q12-psa-migrate.yaml

# 3. Verify updated labels
kubectl get namespace {{.namespace}} -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/warn} / {.metadata.labels.pod-security\.kubernetes\.io/audit}{"\n"}'
```

**Root cause & fix:** Dry-run `warn` and `audit` labels stayed at `baseline`, hiding restricted-profile violations prior to enforcement. Raising both to `restricted` surfaces non-compliant workloads safely before enforcement cutover.
