```bash
# 1. Inspect current Dockerfile hardening guide
cat /opt/course/kf-df-{{.tag}}.md

# 2. Enforce non-root runtime user USER 1000
sed -i.bak 's/USER root/USER 1000/' /opt/course/kf-df-{{.tag}}.md && rm -f /opt/course/kf-df-{{.tag}}.md.bak

# 3. Verify updated standard
grep -n "USER" /opt/course/kf-df-{{.tag}}.md || true
```

**Root cause & fix:** Instructing builds to ship with `USER root` violates container least privilege. Switching the baseline to `USER 1000` ensures images default to non-root execution.
