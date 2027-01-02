```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app.kubernetes.io/name":"{{.pod}}"}},"spec":{"initContainers":[{"name":"{{.initName}}","image":"busybox:1.37","command":["sh","-c","echo ready > /work/boot.ok"],"volumeMounts":[{"name":"work","mountPath":"/work"}]}],"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","cat /work/boot.ok && sleep 3600"],"volumeMounts":[{"name":"work","mountPath":"/work"}]}],"volumes":[{"name":"work","emptyDir":{}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.initContainers[0].name}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` still used the legacy initContainer `legacy-init`. Recreating the Pod with initContainer `{{.initName}}` satisfies the boot-gate contract.
