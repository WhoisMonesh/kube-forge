```bash
# 1. Inspect pod status, command, and Secret references
kubectl describe pod {{.pod}} -n {{.namespace}}
kubectl get secrets -n {{.namespace}}

# 2. Replace Pod with fixed entrypoint and valid secretKeyRef
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); c=o["spec"]["containers"][0]; c["command"]=["/bin/sh","-c","sleep 3600"]; c["env"][0]["valueFrom"]["secretKeyRef"]["name"]="db-creds"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify Running phase, command, and secretKeyRef
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} cmd={.spec.containers[0].command[0]} secret={.spec.containers[0].env[0].valueFrom.secretKeyRef.name}{"\n"}'
```

**Root cause & fix:** Dual startup fault: `Pod/{{.pod}}` executed `/bin/nonexistent_cmd` and referenced retired Secret `db-creds-stale` instead of `db-creds`. Fixing both fields in the replaced Pod restores `Running` status.
