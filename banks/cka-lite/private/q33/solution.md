```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: LimitRange
metadata: { name: default-limits, namespace: {{.namespace}} }
spec:
  limits:
    - type: Container
      default: { memory: {{.mem}} }
EOF
```
