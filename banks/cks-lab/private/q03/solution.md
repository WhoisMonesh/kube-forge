```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"securityContext":{"runAsUser":{{.uid}},"runAsNonRoot":true,"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='uid={.spec.securityContext.runAsUser} seccomp={.spec.securityContext.seccompProfile.type}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran as UID `0` with `Unconfined` seccomp. Recreating it with `runAsUser: {{.uid}}` and `RuntimeDefault` seccomp enforces syscall isolation.
