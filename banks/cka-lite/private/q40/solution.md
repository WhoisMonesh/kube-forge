```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  priorityClassName: system-cluster-critical
  containers: [{ name: app, image: busybox:1.37, command: ["sleep", "3600"] }]
EOF
```
