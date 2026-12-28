```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: apps/v1
kind: Deployment
metadata: { name: {{.dep}}, namespace: {{.namespace}} }
spec:
  replicas: 2
  selector: { matchLabels: { app: {{.dep}} } }
  template:
    metadata: { labels: { app: {{.dep}} } }
    spec:
      topologySpreadConstraints:
        - maxSkew: 1
          topologyKey: kubernetes.io/hostname
          whenUnsatisfiable: ScheduleAnyway
          labelSelector: { matchLabels: { app: {{.dep}} } }
      containers: [{ name: app, image: busybox:1.37, command: ["sleep", "3600"] }]
EOF
```
