```bash
# 1. Inspect current ConfigMap data and deployment status
kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml
kubectl get deployment cfg-app -n {{.namespace}}

# 2. Update APP_MODE in place and re-apply
sed -i.bak 's/APP_MODE: staging/APP_MODE: prod/' /opt/course/cka-q21-cfg.yaml && rm -f /opt/course/cka-q21-cfg.yaml.bak
kubectl apply -f /opt/course/cka-q21-cfg.yaml

# 3. Verify ConfigMap value and deployment readiness
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.data.APP_MODE}{"\n"}'
```

**Root cause & fix:** `ConfigMap/{{.cm}}` was seeded with `APP_MODE: staging` instead of `prod`. Updating the value in `/opt/course/cka-q21-cfg.yaml` and re-applying configures `Deployment/cfg-app` for production mode.
