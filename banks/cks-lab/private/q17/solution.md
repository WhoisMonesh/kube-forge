```bash
# 1. Inspect current ResourceQuota cap
kubectl get resourcequota sec-quota -n {{.namespace}} -o jsonpath='{.spec.hard.pods}{"\n"}'

# 2. Lower pods cap to 10 and re-apply
sed -i.bak 's/pods: "200"/pods: "10"/' /opt/course/cks-q17-dos-quota.yaml && rm -f /opt/course/cks-q17-dos-quota.yaml.bak
kubectl apply -f /opt/course/cks-q17-dos-quota.yaml

# 3. Verify updated ResourceQuota
kubectl get resourcequota sec-quota -n {{.namespace}} -o jsonpath='{.spec.hard.pods}{"\n"}'
```

**Root cause & fix:** A `200`-pod quota leaves shared nodes exposed to runaway deployment exhaustion. Reducing `spec.hard.pods` to `10` limits blast radius inside `{{.namespace}}`.
