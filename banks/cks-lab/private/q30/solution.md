```bash
cat <<'EOF' > /opt/course/kf-harden-{{.tag}}.md
# Host Hardening
- PermitRootLogin no
- Disable unused systemd services
EOF
```
