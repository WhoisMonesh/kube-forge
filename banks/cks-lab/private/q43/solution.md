```bash
cat <<'EOF' > /opt/course/kf-imgpol-{{.tag}}.yaml
allowedRegistries:
  - {{.registry}}
EOF
```
