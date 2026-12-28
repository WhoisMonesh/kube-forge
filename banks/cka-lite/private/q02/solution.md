```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.routeName}}
  namespace: {{.namespace}}
spec:
  parentRefs:
    - name: forge-gw
  rules:
    - matches:
        - path: { type: PathPrefix, value: /api }
      backendRefs:
        - name: {{.service}}
          port: {{.port}}
EOF
```
