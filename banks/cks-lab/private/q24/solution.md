```bash
# 1. Inspect current excessive RBAC rule
kubectl auth can-i delete pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Scope Role strictly to reading pods/log and re-apply
sed -i.bak   -e 's/resources: \["pods"\]/resources: ["pods\/log"]/'   -e 's/verbs: \["get", "delete"\]/verbs: ["get"]/'   /opt/course/cks-q24-logs-rbac.yaml && rm -f /opt/course/cks-q24-logs-rbac.yaml.bak
kubectl apply -f /opt/course/cks-q24-logs-rbac.yaml

# 3. Verify pods/log allowed and pod delete denied
kubectl auth can-i get pods/log -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** Granting `delete` on `pods` violated least privilege and failed to grant `pods/log`. Scoping the Role strictly to `get` on `pods/log` fixes both gaps.
