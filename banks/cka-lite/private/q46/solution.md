```bash
# 1. Inspect current NetworkPolicy selector
kubectl get networkpolicy allow-from-frontend -n {{.namespace}} -o yaml

# 2. Target backend pods in place and re-apply
sed -i.bak 's/role: wrong-role/role: backend/' /opt/course/cka-q46-allow-fe.yaml && rm -f /opt/course/cka-q46-allow-fe.yaml.bak
kubectl apply -f /opt/course/cka-q46-allow-fe.yaml

# 3. Verify updated NetworkPolicy
kubectl get networkpolicy allow-from-frontend -n {{.namespace}} -o jsonpath='{.spec.podSelector.matchLabels.role} / {.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/allow-from-frontend` selected `role: wrong-role`, leaving `role: backend` pods unprotected. Fixing the selector to `role: backend` restricts inbound access strictly to `frontend` pods.
