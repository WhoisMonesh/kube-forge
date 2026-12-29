```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); c=o["spec"]["containers"][0]; c.setdefault("securityContext",{})["readOnlyRootFilesystem"]=True; c["volumeMounts"][0]["mountPath"]="/tmp"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem} {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` had `readOnlyRootFilesystem: false` and mounted its scratch volume at `/var/wrong-cache`. Hardening the root filesystem to read-only while mounting writable cache at `/tmp` resolves both security and runtime failures.
