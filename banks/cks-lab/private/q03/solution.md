```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["securityContext"]={"runAsUser":{{.uid}},"runAsNonRoot":True,"seccompProfile":{"type":"RuntimeDefault"}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='uid={.spec.securityContext.runAsUser} seccomp={.spec.securityContext.seccompProfile.type}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran as UID `0` with `Unconfined` seccomp. Recreating it with `runAsUser: {{.uid}}` and `RuntimeDefault` seccomp enforces syscall isolation.
