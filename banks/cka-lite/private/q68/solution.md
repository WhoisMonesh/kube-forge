```bash
kubectl describe replicaset -n {{.namespace}}
kubectl patch resourcequota team-quota -n {{.namespace}} -p '{"spec":{"hard":{"pods":"{{.replicas}}"}}}'
kubectl scale deployment/{{.app}} -n {{.namespace}} --replicas=2
kubectl scale deployment/{{.app}} -n {{.namespace}} --replicas={{.replicas}}
kubectl rollout status deployment/{{.app}} -n {{.namespace}} --timeout=90s
```

**Root cause & fix:** the namespace quota allowed 2 pods, so the ReplicaSet's create calls were rejected. Raising it to the approved limit lets the rest be created; scaling down and up again makes the controller retry at once instead of after its growing back-off delay. A `rollout restart` would hang here: it needs one extra Pod during the update, and the quota has no room for it.
