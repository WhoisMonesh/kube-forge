```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); sc=o["spec"]["containers"][0].setdefault("securityContext",{}); sc["capabilities"]={"drop":["ALL"]}; sc["readOnlyRootFilesystem"]=True; sc["allowPrivilegeEscalation"]=False; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` retained default Linux capabilities and a writable root filesystem. Dropping `ALL` capabilities, enabling `readOnlyRootFilesystem`, and blocking privilege escalation hardens the container.
