```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.capabilities}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0].setdefault("securityContext",{})["capabilities"]={"drop":["ALL"],"add":["NET_BIND_SERVICE"]}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.capabilities}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` dropped only `NET_RAW` and added dangerous `SYS_ADMIN`. Dropping `ALL` and adding only `NET_BIND_SERVICE` adheres to least privilege.
