```bash
# 1. Inspect current deployment replicas
kubectl get deployment {{.dep}} -n {{.namespace}}

# 2. Restore replica count in live cluster and manifest
kubectl scale deployment/{{.dep}} -n {{.namespace}} --replicas={{.replicas}}
sed -i.bak 's/^\(  replicas: \)0$/\1{{.replicas}}/' /opt/course/cka-q28-revive.yaml && rm -f /opt/course/cka-q28-revive.yaml.bak

# 3. Verify ready replicas
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.replicas}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` was left at `replicas: 0`, causing complete unavailability. Scaling back to `{{.replicas}}` and syncing `/opt/course/cka-q28-revive.yaml` restores service capacity.
