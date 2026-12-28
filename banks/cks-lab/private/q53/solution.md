```bash
cat <<'EOF' > /opt/course/kf-fshell-{{.tag}}.yaml
- rule: Shell Spawned in Container
  desc: Detect interactive shell inside container
  condition: container.id != host and proc.name in (bash, sh)
  output: "Shell spawned (proc=%proc.name container=%container.id)"
  priority: WARNING
EOF
```
