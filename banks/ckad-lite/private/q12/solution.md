```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.deploy}}
  namespace: {{.namespace}}
spec:
  replicas: 2
  selector:
    matchLabels: { app: {{.deploy}} }
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: {{.maxUnavail}}
  template:
    metadata:
      labels: { app: {{.deploy}} }
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
EOF
```
