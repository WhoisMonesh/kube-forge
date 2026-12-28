```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata: { name: {{.pdb}}, namespace: {{.namespace}} }
spec:
  minAvailable: 1
  selector: { matchLabels: { app: web } }
EOF
```
