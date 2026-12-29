```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='hostPID={.spec.hostPID} hostNetwork={.spec.hostNetwork}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["hostPID"]=False; o["spec"]["hostNetwork"]=False; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='hostPID={.spec.hostPID} hostNetwork={.spec.hostNetwork}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` shared the node's PID and network namespaces. Recreating it with `hostPID: false` and `hostNetwork: false` restores container isolation.
