```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: {{.pvc}}
  namespace: {{.namespace}}
spec:
  accessModes: ["ReadWriteOnce"]
  resources:
    requests:
      storage: {{.size}}
EOF
```
