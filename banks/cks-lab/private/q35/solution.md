```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: apps/v1
kind: Deployment
metadata: { name: {{.dep}}, namespace: {{.namespace}} }
spec:
  replicas: 1
  selector: { matchLabels: { app: {{.dep}} } }
  template:
    metadata: { labels: { app: {{.dep}} } }
    spec:
      securityContext: { runAsNonRoot: true, runAsUser: 1000 }
      containers:
        - { name: app, image: busybox:1.37, command: ["sleep", "3600"] }
EOF
```
