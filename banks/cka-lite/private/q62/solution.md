```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml
kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch configmap {{.cm}} -n {{.namespace}} --type=merge -p '{"data":{"greeting":"hello"}}'
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}"},"spec":{"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"volumeMounts":[{"name":"cfg","mountPath":"/etc/cfg"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}],"volumes":[{"name":"cfg","configMap":{"name":"{{.cm}}"}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.data.greeting}{"\n"}'
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** `ConfigMap/{{.cm}}` had drifted `greeting: goodbye` and `Pod/{{.pod}}` mounted it at `/etc/wrong-cfg`. Updating both restores `/etc/cfg` mounting and expected content.
