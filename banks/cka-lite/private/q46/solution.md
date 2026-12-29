```bash
# 1. Inspect existing NetworkPolicies and pod labels
kubectl get netpol -n {{.namespace}} -o yaml
kubectl get pods -n {{.namespace}} --show-labels

# 2. Patch allow-frontend to admit only role=frontend on TCP 8080
kubectl patch networkpolicy allow-frontend -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{"matchLabels":{"role":"api"}},"policyTypes":["Ingress"],"ingress":[{"from":[{"podSelector":{"matchLabels":{"role":"frontend"}}}],"ports":[{"protocol":"TCP","port":8080}]}]}}'

# 3. Verify positive (8080 allowed) and negative (9090 & db blocked) traffic
kubectl exec -n {{.namespace}} pod/frontend -- wget -qO- -T 3 http://api:8080
! kubectl exec -n {{.namespace}} pod/frontend -- wget -qO- -T 2 http://api:9090
! kubectl exec -n {{.namespace}} pod/db -- wget -qO- -T 2 http://api:8080
```

**Root cause & fix:** `NetworkPolicy/allow-frontend` admitted `role: wrong-role` on admin port `9090` instead of `role: frontend` on public port `8080`. Patching both the peer selector and port restores frontend-to-API traffic while keeping admin port `9090` and `db` callers blocked.
