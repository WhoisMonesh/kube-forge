```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  containers:
    - name: web
      image: nginx:1.27-alpine
      readinessProbe:
        tcpSocket: { port: 80 }
        initialDelaySeconds: {{.delay}}
EOF
```
