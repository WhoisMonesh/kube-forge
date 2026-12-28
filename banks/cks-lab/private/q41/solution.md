```bash
kubectl -n {{.namespace}} create secret generic {{.secret}} --from-literal=DB_PASS=rotated123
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
        - name: DB_PASS
          valueFrom:
            secretKeyRef: { name: {{.secret}}, key: DB_PASS }
EOF
```
