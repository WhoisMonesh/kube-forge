```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  automountServiceAccountToken: false
  containers:
    - name: app
      image: nginx:1.27-alpine
EOF
```
