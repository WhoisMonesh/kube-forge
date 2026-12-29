```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["securityContext"]={"runAsNonRoot":True,"runAsUser":{{.uid}}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext.runAsNonRoot} {.spec.securityContext.runAsUser}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` executed as root (`runAsUser: 0`). Replacing it with `runAsNonRoot: true` and `runAsUser: {{.uid}}` enforces non-root execution.
