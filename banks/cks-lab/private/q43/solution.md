```bash
# 1. Inspect current allowed registry policy
cat /opt/course/kf-imgpol-{{.tag}}.yaml

# 2. Replace untrusted registry with approved corporate registry
sed -i.bak 's|docker.io/untrusted-community|{{.registry}}|' /opt/course/kf-imgpol-{{.tag}}.yaml && rm -f /opt/course/kf-imgpol-{{.tag}}.yaml.bak

# 3. Verify updated allowlist
cat /opt/course/kf-imgpol-{{.tag}}.yaml
```

**Root cause & fix:** Allowing `docker.io/untrusted-community` lets unverified third-party images into production. Updating `allowedPrefixes` to `{{.registry}}` restricts deployments strictly to trusted corporate images.
