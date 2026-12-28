```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  initContainers:
    - name: log-sidecar
      image: busybox:1.37
      restartPolicy: Always
      command: ["sh", "-c", "sleep 3600"]
  containers:
    - name: app
      image: nginx:1.27-alpine
EOF
```
