```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: {{.policy}}
  namespace: {{.namespace}}
spec:
  podSelector: {}
  policyTypes: [Ingress, Egress]
EOF
```
