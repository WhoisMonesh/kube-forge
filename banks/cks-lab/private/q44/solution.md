```bash
cat <<'EOF' > /opt/course/kf-cosign-{{.tag}}.yaml
policy: cosign-verify
verifySignature: true
requireSBOM: true
EOF
```
