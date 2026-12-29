```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["securityContext"]={"runAsUser":{{.uid}},"fsGroup":{{.uid}},"runAsNonRoot":True}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='uid={.spec.securityContext.runAsUser} fsGroup={.spec.securityContext.fsGroup}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran with UID/fsGroup `0`. Recreating it with `runAsUser: {{.uid}}` and `fsGroup: {{.uid}}` enforces non-root volume ownership.
