```bash
cat <<'EOF' > {{.rulePath}}
- rule: Detect Shell
  desc: Alert on interactive shell inside container
  condition: spawned_process and container and proc.name in (sh, bash)
  output: "Shell spawned (pod=%k8s.pod.name)"
  priority: WARNING
EOF
```
