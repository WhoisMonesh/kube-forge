```bash
kubectl rollout history deployment/{{.app}} -n {{.namespace}}
kubectl rollout undo deployment/{{.app}} -n {{.namespace}}
kubectl rollout status deployment/{{.app}} -n {{.namespace}} --timeout=90s
```

**Root cause & fix:** the release pointed at an image tag that does not exist. The rolling update kept the old pods running; `rollout undo` returns the pod template to the working revision. In a GitOps setup, also revert the commit so the bad tag is not applied again.
