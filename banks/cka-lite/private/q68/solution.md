```bash
kubectl describe replicaset -n {{.namespace}}
kubectl patch resourcequota team-quota -n {{.namespace}} -p '{"spec":{"hard":{"pods":"{{.replicas}}"}}}'
kubectl rollout restart deployment/{{.app}} -n {{.namespace}}
kubectl rollout status deployment/{{.app}} -n {{.namespace}} --timeout=90s
```

**Root cause & fix:** the namespace quota allowed 2 pods, so the ReplicaSet's create calls were rejected. Raising it to the approved limit lets the rest be created; the restart avoids waiting for the controller's retry delay.
