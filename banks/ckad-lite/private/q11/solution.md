```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  containers:
    - name: app
      image: nginx:1.27-alpine
      resources:
        requests: { memory: 64Mi, cpu: 100m }
        limits: { memory: {{.memLim}}, cpu: 250m }
EOF
```
