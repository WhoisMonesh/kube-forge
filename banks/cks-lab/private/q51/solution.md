```bash
# 1. Inspect current AuditPolicy
cat /opt/course/kf-audh-{{.tag}}.yaml

# 2. Silence health-probe nonResourceURLs with level: None
sed -i.bak 's/level: RequestResponse/level: None/' /opt/course/kf-audh-{{.tag}}.yaml && rm -f /opt/course/kf-audh-{{.tag}}.yaml.bak

# 3. Verify updated rule
grep -n "level:\|healthz" /opt/course/kf-audh-{{.tag}}.yaml || true
```

**Root cause & fix:** Verbose logging of high-frequency kubelet `/healthz*` probes bloated audit storage and buried real security events. Changing that rule to `level: None` drops probe noise cleanly.
