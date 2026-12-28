```bash
# 1. Inspect current ResourceQuota object limits
kubectl describe resourcequota obj-quota -n {{.namespace}}

# 2. Tighten services and secrets caps in place and re-apply
sed -i.bak   -e 's/services: "50"/services: "{{.maxSvc}}"/'   -e 's/secrets: "50"/secrets: "5"/'   /opt/course/cka-q32-obj-quota.yaml && rm -f /opt/course/cka-q32-obj-quota.yaml.bak
kubectl apply -f /opt/course/cka-q32-obj-quota.yaml

# 3. Verify quota caps
kubectl get resourcequota obj-quota -n {{.namespace}} -o jsonpath='{.spec.hard.services} / {.spec.hard.secrets}{"\n"}'
```

**Root cause & fix:** `ResourceQuota/obj-quota` allowed `50` Services and `50` Secrets, exceeding tenant guardrails. Tightening the limits to `{{.maxSvc}}` and `5` in `/opt/course/cka-q32-obj-quota.yaml` enforces the approved object budget.
