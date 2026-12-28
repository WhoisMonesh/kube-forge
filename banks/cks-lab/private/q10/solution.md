```bash
cat <<'EOF' > {{.outFile}}
#!/usr/bin/env bash
trivy image --severity HIGH,CRITICAL --exit-code 1 "$1"
EOF
chmod +x {{.outFile}}
```
