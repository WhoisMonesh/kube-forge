```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: ServiceAccount
metadata: { name: {{.sa}}, namespace: {{.namespace}} }
imagePullSecrets:
  - name: {{.secret}}
EOF
```
