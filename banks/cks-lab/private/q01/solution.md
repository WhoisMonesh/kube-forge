```bash
# 1. Inspect current PSA labels
kubectl get namespace {{.namespace}} --show-labels

# 2. Enforce restricted PSA profile in place and re-apply
sed -i.bak 's|pod-security.kubernetes.io/enforce: privileged|pod-security.kubernetes.io/enforce: restricted|' /opt/course/cks-q01-psa-ns.yaml && rm -f /opt/course/cks-q01-psa-ns.yaml.bak
kubectl apply -f /opt/course/cks-q01-psa-ns.yaml

# 3. Verify enforced PSA label
kubectl get namespace {{.namespace}} -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/enforce}{"\n"}'
```

**Root cause & fix:** `Namespace/{{.namespace}}` enforced the `privileged` PSA profile, allowing unsafe pod specs in a regulated namespace. Updating `pod-security.kubernetes.io/enforce` to `restricted` blocks privileged pods at admission time.
