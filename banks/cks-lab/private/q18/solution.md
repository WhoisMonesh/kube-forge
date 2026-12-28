```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: { name: {{.route}}, namespace: {{.namespace}} }
spec:
  parentRefs: [{ name: forge-gw, namespace: default }]
  rules:
    - matches: [{ path: { type: Exact, value: /healthz } }]
      backendRefs: [{ name: health-svc, port: 80 }]
EOF
```
