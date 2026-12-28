```bash
# 1. Compare pod labels with Service selector and check endpoints
kubectl get pods -n {{.namespace}} --show-labels
kubectl get endpoints {{.svc}} -n {{.namespace}}

# 2. Fix the mismatched selector in place and re-apply
sed -i.bak 's/app: api-typo/app: api-app/' /opt/course/cka-q17-svc-selector.yaml && rm -f /opt/course/cka-q17-svc-selector.yaml.bak
kubectl apply -f /opt/course/cka-q17-svc-selector.yaml

# 3. Verify Service now has active endpoints
kubectl get endpoints {{.svc}} -n {{.namespace}}
```

**Root cause & fix:** `Service/{{.svc}}` selected `app: api-typo` while the `api-app` pods carry `app: api-app`, producing zero Endpoints. Fixing the selector aligns the Service with the running pods and populates Endpoints immediately.
