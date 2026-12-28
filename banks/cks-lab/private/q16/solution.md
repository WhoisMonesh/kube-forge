```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: { name: zero-trust-deny, namespace: {{.namespace}} }
spec:
  podSelector: {}
  policyTypes: ["Ingress", "Egress"]
EOF
```
