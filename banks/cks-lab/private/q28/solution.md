```bash
# 1. Check current excessive privilege
kubectl auth can-i delete endpoints -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Restrict Role to read-only and re-apply
sed -i.bak 's/, "delete"//' /opt/course/cks-q28-ep-rbac.yaml && rm -f /opt/course/cks-q28-ep-rbac.yaml.bak
kubectl apply -f /opt/course/cks-q28-ep-rbac.yaml

# 3. Verify read allowed and delete denied
kubectl auth can-i get endpoints -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete endpoints -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** Allowing `delete` on `endpoints` lets compromised discovery agents blackhole Service traffic. Removing `delete` restores read-only endpoint discovery.
