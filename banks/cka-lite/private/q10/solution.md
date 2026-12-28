```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: {{.pc}}
value: {{.value}}
globalDefault: false
description: "High priority class for critical services"
EOF
```
