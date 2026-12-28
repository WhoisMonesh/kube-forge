```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: apps/v1
kind: StatefulSet
metadata: { name: {{.sts}}, namespace: {{.namespace}} }
spec:
  serviceName: {{.sts}}-svc
  replicas: 2
  selector: { matchLabels: { app: {{.sts}} } }
  template:
    metadata: { labels: { app: {{.sts}} } }
    spec:
      containers:
        - { name: db, image: busybox:1.37, command: ["sleep", "3600"] }
EOF
```
