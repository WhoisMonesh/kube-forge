```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: { name: allow-metrics-scrape, namespace: {{.namespace}} }
spec:
  podSelector: {}
  policyTypes: ["Ingress"]
  ingress:
    - from: [{ namespaceSelector: { matchLabels: { purpose: monitoring } } }]
      ports: [{ protocol: TCP, port: 9090 }]
EOF
```
