```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: batch/v1
kind: Job
metadata: { name: {{.job}}, namespace: {{.namespace}} }
spec:
  completions: {{.completions}}
  parallelism: 2
  template:
    spec:
      restartPolicy: Never
      containers:
        - { name: worker, image: busybox:1.37, command: ["echo", "done"] }
EOF
```
