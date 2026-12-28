```bash
# 1. Inspect current ResourceQuota
kubectl describe resourcequota secrets-cap -n {{.namespace}}

# 2. Tighten secrets quota to 5 and re-apply
sed -i.bak 's/secrets: "100"/secrets: "5"/' /opt/course/cks-q13-sec-quota.yaml && rm -f /opt/course/cks-q13-sec-quota.yaml.bak
kubectl apply -f /opt/course/cks-q13-sec-quota.yaml

# 3. Verify updated quota
kubectl get resourcequota secrets-cap -n {{.namespace}} -o jsonpath='{.spec.hard.secrets}{"\n"}'
```

**Root cause & fix:** Allowing `100` Secrets in a sensitive namespace increases credential sprawl and etcd footprint. Capping `secrets` at `5` enforces tighter secret hygiene.
