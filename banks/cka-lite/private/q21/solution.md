```bash
# 1. Inspect ConfigMap data and Deployment env reference
kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml
kubectl get deployment api-deploy -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].env[0]}{"\n"}'

# 2. Patch ConfigMap value and Deployment configMapKeyRef live
kubectl patch configmap {{.cm}} -n {{.namespace}} --type=merge -p '{"data":{"APP_MODE":"prod"}}'
kubectl patch deployment api-deploy -n {{.namespace}} --type=merge -p '{"spec":{"template":{"spec":{"containers":[{"name":"app","env":[{"name":"APP_MODE","valueFrom":{"configMapKeyRef":{"name":"{{.cm}}","key":"APP_MODE"}}}]}]}}}}'

# 3. Verify ready replicas and config value
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.data.APP_MODE}{"\n"}'
kubectl rollout status deployment/api-deploy -n {{.namespace}}
```

**Root cause & fix:** Dual configuration fault: `ConfigMap/{{.cm}}` drifted to `APP_MODE: staging`, and `Deployment/api-deploy` referenced nonexistent `{{.cm}}-stale`. Patching both objects live restores production config and brings the Deployment ready.
