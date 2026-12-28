```bash
# 1. Inspect current imagePullSecrets
kubectl get sa {{.sa}} -n {{.namespace}} -o jsonpath='{.imagePullSecrets[*].name}{"\n"}'

# 2. Switch imagePullSecret to the active registry secret and re-apply
sed -i.bak 's/stale-regcred/{{.secret}}/' /opt/course/cks-q46-ips.yaml && rm -f /opt/course/cks-q46-ips.yaml.bak
kubectl apply -f /opt/course/cks-q46-ips.yaml

# 3. Verify updated pull secret
kubectl get sa {{.sa}} -n {{.namespace}} -o jsonpath='{.imagePullSecrets[0].name}{"\n"}'
```

**Root cause & fix:** `ServiceAccount/{{.sa}}` referenced an expired pull secret (`stale-regcred`). Updating it to `{{.secret}}` restores authenticated pulls from the private registry.
