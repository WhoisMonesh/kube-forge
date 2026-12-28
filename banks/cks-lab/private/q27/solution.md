```bash
# 1. Inspect current immutable flag
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.immutable}{"\n"}'

# 2. Mark ConfigMap immutable in place and re-apply
sed -i.bak 's/immutable: false/immutable: true/' /opt/course/cks-q27-imm-cm.yaml && rm -f /opt/course/cks-q27-imm-cm.yaml.bak
kubectl apply -f /opt/course/cks-q27-imm-cm.yaml

# 3. Verify immutability
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.immutable}{"\n"}'
```

**Root cause & fix:** Leaving `immutable: false` allowed in-place modification of sensitive authentication settings. Flipping it to `true` protects against accidental or malicious mutation.
