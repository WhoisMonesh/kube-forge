```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: { name: deny-ingress, namespace: {{.namespace}} }
spec:
  podSelector: {}
  policyTypes: ["Ingress"]
EOF
```
