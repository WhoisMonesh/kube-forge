```bash
# 1. Inspect current Falco rule
cat /opt/course/kf-fshd-{{.tag}}.yaml

# 2. Point rule to /etc/shadow and escalate severity to CRITICAL
sed -i.bak   -e 's|/etc/hostname|/etc/shadow|'   -e 's/priority: INFO/priority: CRITICAL/'   /opt/course/kf-fshd-{{.tag}}.yaml && rm -f /opt/course/kf-fshd-{{.tag}}.yaml.bak

# 3. Verify updated rule
cat /opt/course/kf-fshd-{{.tag}}.yaml
```

**Root cause & fix:** Watching `/etc/hostname` at `INFO` level ignored credential theft attempts targeting password hashes. Updating the condition to `/etc/shadow` with `CRITICAL` severity catches sensitive file reads immediately.
