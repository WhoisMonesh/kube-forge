```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}","tier":"dedicated-worker"}},"spec":{"tolerations":[{"key":"{{.taintKey}}","operator":"Equal","value":"{{.taintVal}}","effect":"NoSchedule"}],"containers":[{"name":"worker","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.tolerations[0].key}={.spec.tolerations[0].value}:{.spec.tolerations[0].effect}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` carried a mismatched toleration (`wrong-key`/`PreferNoSchedule`) and could not schedule onto dedicated tainted nodes. Replacing the Pod with the matching `{{.taintKey}}={{.taintVal}}:NoSchedule` toleration fixes scheduling.
