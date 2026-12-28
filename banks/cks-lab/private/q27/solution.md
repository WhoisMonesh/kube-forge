```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: ConfigMap
metadata: { name: {{.cm}}, namespace: {{.namespace}} }
immutable: true
data:
  mode: strict
EOF
```
