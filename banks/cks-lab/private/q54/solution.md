```bash
cat <<'EOF' > /opt/course/kf-fshd-{{.tag}}.yaml
- rule: Read Sensitive Shadow File
  desc: Alert on reading /etc/shadow
  condition: fd.name = /etc/shadow
  output: "Shadow file accessed (user=%user.name)"
  priority: CRITICAL
EOF
```
