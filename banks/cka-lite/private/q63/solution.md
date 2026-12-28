```bash
kubectl -n {{.namespace}} create secret generic {{.secret}} --from-literal=TOKEN=s3cr3t
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  containers:
    - name: app
      image: busybox:1.37
      command: ["sleep", "3600"]
      env:
        - name: API_TOKEN
          valueFrom:
            secretKeyRef: { name: {{.secret}}, key: TOKEN }
EOF
```
