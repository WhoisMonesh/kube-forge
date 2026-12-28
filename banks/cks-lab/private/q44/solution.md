```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - { name: app, image: "busybox@sha256:9ae97d36d26566ff84e90df0c0737f8a359b21015471440858628aa3e11baf34", command: ["sleep", "3600"] }
EOF
```
