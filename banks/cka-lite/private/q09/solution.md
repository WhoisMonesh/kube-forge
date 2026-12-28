```bash
# 1. Inspect current ResourceQuota limits
kubectl describe resourcequota {{.quota}} -n {{.namespace}}

# 2. Tighten the pods hard limit in place and re-apply
sed -i.bak 's/pods: "100"/pods: "{{.pods}}"/' /opt/course/cka-q09-quota.yaml && rm -f /opt/course/cka-q09-quota.yaml.bak
kubectl apply -f /opt/course/cka-q09-quota.yaml

# 3. Verify updated hard cap
kubectl get resourcequota {{.quota}} -n {{.namespace}} -o jsonpath='{.spec.hard.pods}{"\n"}'
```

**Root cause & fix:** `ResourceQuota/{{.quota}}` left the pod limit at `100`, failing tenant isolation requirements. Lowering `spec.hard.pods` to `{{.pods}}` in `/opt/course/cka-q09-quota.yaml` and re-applying enforces the approved namespace budget.
