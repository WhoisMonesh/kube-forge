```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: { name: default-deny-egress, namespace: {{.namespace}} }
spec:
  podSelector: {}
  policyTypes: ["Egress"]
EOF
```
