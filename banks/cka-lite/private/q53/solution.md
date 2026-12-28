```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: apps/v1
kind: DaemonSet
metadata: { name: {{.ds}}, namespace: {{.namespace}} }
spec:
  selector: { matchLabels: { app: {{.ds}} } }
  template:
    metadata: { labels: { app: {{.ds}} } }
    spec:
      containers:
        - { name: agent, image: busybox:1.37, command: ["sleep", "3600"] }
EOF
```
