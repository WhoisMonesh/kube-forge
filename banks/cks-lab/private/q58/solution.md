```bash
cat <<'EOF' > /opt/course/kf-audrb-{{.tag}}.yaml
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: Metadata
    resources:
      - group: "rbac.authorization.k8s.io"
        resources: ["roles", "rolebindings"]
EOF
```
