```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
spec:
  type: ClusterIP
  selector:
    app: web
  ports:
    - name: http
      port: {{.port}}
      targetPort: http
EOF
```
