```bash
kubectl -n {{.namespace}} delete pod {{.pod}} --ignore-not-found --grace-period=0 --force
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - { name: app, image: "busybox:1.37", command: ["sleep", "3600"] }
EOF
```
