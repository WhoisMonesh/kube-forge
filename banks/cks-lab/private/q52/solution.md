```bash
# 1. Inspect current AuditPolicy
cat /opt/course/kf-audcm-{{.tag}}.yaml

# 2. Raise configmaps audit level to RequestResponse
sed -i.bak 's/level: Metadata/level: RequestResponse/' /opt/course/kf-audcm-{{.tag}}.yaml && rm -f /opt/course/kf-audcm-{{.tag}}.yaml.bak

# 3. Verify updated rule
cat /opt/course/kf-audcm-{{.tag}}.yaml
```

**Root cause & fix:** Logging `configmaps` at `Metadata` omits the actual before/after configuration diff needed for forensic investigations. Raising it to `RequestResponse` records full payload changes.
