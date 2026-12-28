```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: { name: egress-internal-only, namespace: {{.namespace}} }
spec:
  podSelector: {}
  policyTypes: ["Egress"]
  egress:
    - to: [{ ipBlock: { cidr: 10.0.0.0/8 } }]
EOF
```
