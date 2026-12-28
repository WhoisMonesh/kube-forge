```bash
# 1. Inspect current deployment status
kubectl get deployment {{.app}} -n {{.namespace}} -o wide

# 2. Scale in-place and sync the staged manifest
kubectl scale deployment/{{.app}} -n {{.namespace}} --replicas={{.replicas}}
sed -i.bak 's/^\(  replicas: \)1$/\1{{.replicas}}/' /opt/course/cka-q03-deploy.yaml && rm -f /opt/course/cka-q03-deploy.yaml.bak

# 3. Verify replica count
kubectl get deployment {{.app}} -n {{.namespace}} -o jsonpath='{.spec.replicas}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.app}}` was left at `replicas: 1` after initial rollout. Scaling the Deployment to `{{.replicas}}` and syncing `/opt/course/cka-q03-deploy.yaml` ensures full capacity and prevents manifest drift.
