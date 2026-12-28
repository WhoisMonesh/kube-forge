```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  securityContext:
    runAsUser: {{.uid}}
    fsGroup: {{.uid}}
  containers:
    - { name: app, image: busybox:1.37, command: ["sleep", "3600"] }
EOF
```
