```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - name: agent
      image: nginx:1.27-alpine
      readinessProbe:
        httpGet: { path: /, port: 80 }
EOF
```
