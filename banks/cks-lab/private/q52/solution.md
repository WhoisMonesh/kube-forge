```bash
cat <<'EOF' > /opt/course/kf-audcm-{{.tag}}.yaml
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: RequestResponse
    resources:
      - group: ""
        resources: ["configmaps"]
EOF
```
