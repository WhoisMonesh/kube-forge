```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: PersistentVolume
metadata: { name: {{.pv}} }
spec:
  capacity: { storage: {{.size}} }
  accessModes: ["ReadWriteOnce"]
  persistentVolumeReclaimPolicy: Retain
  hostPath: { path: /var/tmp/{{.pv}} }
EOF
```
