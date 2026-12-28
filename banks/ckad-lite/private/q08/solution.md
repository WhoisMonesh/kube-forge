```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  initContainers:
    - name: {{.initName}}
      image: busybox:1.37
      command: ["sh", "-c", "echo ready"]
  containers:
    - name: app
      image: nginx:1.27-alpine
EOF
```
