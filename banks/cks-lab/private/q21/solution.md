```bash
# 1. Inspect current automount flag
kubectl get sa {{.sa}} -n {{.namespace}} -o jsonpath='{.automountServiceAccountToken}{"\n"}'

# 2. Disable token automount and re-apply
sed -i.bak 's/automountServiceAccountToken: true/automountServiceAccountToken: false/' /opt/course/cks-q21-sa-sealed.yaml && rm -f /opt/course/cks-q21-sa-sealed.yaml.bak
kubectl apply -f /opt/course/cks-q21-sa-sealed.yaml

# 3. Verify updated setting
kubectl get sa {{.sa}} -n {{.namespace}} -o jsonpath='{.automountServiceAccountToken}{"\n"}'
```

**Root cause & fix:** Defaulting `automountServiceAccountToken: true` leaks bearer tokens into pods that never access the API server. Setting it to `false` enforces least-privilege credential projection.
