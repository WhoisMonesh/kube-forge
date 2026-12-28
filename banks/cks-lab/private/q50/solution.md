```bash
# 1. Inspect current ImagePolicyWebhook config
cat /opt/course/kf-adm-{{.tag}}.yaml

# 2. Switch ImagePolicyWebhook to fail closed
sed -i.bak 's/defaultAllow: true/defaultAllow: false/' /opt/course/kf-adm-{{.tag}}.yaml && rm -f /opt/course/kf-adm-{{.tag}}.yaml.bak

# 3. Verify updated config
grep -n "ImagePolicyWebhook\|defaultAllow" /opt/course/kf-adm-{{.tag}}.yaml || true
```

**Root cause & fix:** Setting `defaultAllow: true` allows images straight into the cluster during webhook outages. Setting `defaultAllow: false` ensures ImagePolicyWebhook fails closed.
