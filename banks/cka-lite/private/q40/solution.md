```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata: { name: {{.pc}} }
value: {{.val}}
globalDefault: false
description: "High priority workloads"
EOF
```
