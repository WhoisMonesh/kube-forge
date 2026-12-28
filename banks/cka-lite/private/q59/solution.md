```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - { name: app, image: busybox:1.37, command: ["sleep", "3600"], volumeMounts: [{ name: logs, mountPath: /var/log/app }] }
    - { name: log-shipper, image: busybox:1.37, command: ["sleep", "3600"], volumeMounts: [{ name: logs, mountPath: /var/log/app }] }
  volumes:
    - { name: logs, emptyDir: {} }
EOF
```
