```bash
kubectl -n {{.namespace}} delete pod {{.pod}} --force --grace-period=0
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - { name: app, image: busybox:1.37, command: ["sleep", "3600"], securityContext: { privileged: false } }
EOF
```
