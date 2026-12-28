```bash
cat <<'EOF' > /opt/course/kf-fnet-{{.tag}}.yaml
- rule: Outbound Mining Port Connection
  desc: Detect outbound TCP connection to stratum port 3333
  condition: evt.type = connect and fd.rport = 3333
  output: "Suspicious outbound connection (ip=%fd.rip port=%fd.rport)"
  priority: WARNING
EOF
```
