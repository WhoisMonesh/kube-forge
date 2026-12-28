```bash
cat <<'EOF' > /opt/course/kf-audh-{{.tag}}.yaml
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: None
    nonResourceURLs: ["/healthz*"]
EOF
```
