```bash
cat <<'EOF' > /opt/course/kf-fpkg-{{.tag}}.yaml
- rule: Package Manager Executed
  desc: Detect runtime package install in container
  condition: container.id != host and proc.name in (apt, apt-get, apk)
  output: "Package manager executed (proc=%proc.name)"
  priority: ERROR
EOF
```
