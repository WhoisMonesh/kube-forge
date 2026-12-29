```bash
# 1. Inspect NetworkPolicy and pod labels
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o yaml
kubectl get pods -n {{.namespace}} --show-labels

# 2. Patch NetworkPolicy to permit only role={{.role}} on TCP 8080
kubectl patch networkpolicy {{.policy}} -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{"matchLabels":{"app":"api"}},"policyTypes":["Ingress"],"ingress":[{"from":[{"podSelector":{"matchLabels":{"role":"{{.role}}"}}}],"ports":[{"protocol":"TCP","port":8080}]}]}}'

# 3. Verify positive and negative connectivity
kubectl exec -n {{.namespace}} pod/web-client -- wget -qO- -T 3 http://api:8080
! kubectl exec -n {{.namespace}} pod/rogue-client -- wget -qO- -T 2 http://api:8080
```

**Root cause & fix:** `NetworkPolicy/{{.policy}}` admitted `role: untrusted` instead of `role: {{.role}}`. Patching the ingress peer selector restores legitimate client access while isolating the API from untrusted pods.
