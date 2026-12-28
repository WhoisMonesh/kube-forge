```bash
# 1. Inspect current automount setting
kubectl get sa {{.sa}} -n {{.namespace}} -o jsonpath='{.automountServiceAccountToken}{"\n"}'

# 2. Disable token automounting in place and re-apply
sed -i.bak 's/automountServiceAccountToken: true/automountServiceAccountToken: false/' /opt/course/cka-q35-sa.yaml && rm -f /opt/course/cka-q35-sa.yaml.bak
kubectl apply -f /opt/course/cka-q35-sa.yaml

# 3. Verify updated ServiceAccount
kubectl get sa {{.sa}} -n {{.namespace}} -o jsonpath='{.automountServiceAccountToken}{"\n"}'
```

**Root cause & fix:** `ServiceAccount/{{.sa}}` defaulted to `automountServiceAccountToken: true`, unnecessarily exposing API credentials inside pods. Setting it to `false` and re-applying shrinks the blast radius if a container is compromised.
