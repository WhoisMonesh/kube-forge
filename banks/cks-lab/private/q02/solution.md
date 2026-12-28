```bash
cat <<'EOF' > {{.auditPath}}
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: Metadata
    resources:
      - group: ""
        resources: ["secrets"]
EOF
```
