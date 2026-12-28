```bash
# 1. Inspect current SSH hardening baseline
cat /opt/course/kf-harden-{{.tag}}.md

# 2. Disable direct root SSH login
sed -i.bak 's/PermitRootLogin yes/PermitRootLogin no/' /opt/course/kf-harden-{{.tag}}.md && rm -f /opt/course/kf-harden-{{.tag}}.md.bak

# 3. Verify updated checklist
grep -n "PermitRootLogin" /opt/course/kf-harden-{{.tag}}.md || true
```

**Root cause & fix:** Allowing `PermitRootLogin yes` exposes worker nodes to credential-stuffing attacks against UID 0 and weakens audit attribution. Changing it to `PermitRootLogin no` enforces non-root SSH access with auditable `sudo`.
