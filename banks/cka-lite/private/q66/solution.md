```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - name: app
      image: busybox:1.37
      command: ["sleep", "3600"]
      volumeMounts: [{ name: cache, mountPath: /cache }]
  volumes:
    - { name: cache, emptyDir: { sizeLimit: 64Mi } }
EOF
```
