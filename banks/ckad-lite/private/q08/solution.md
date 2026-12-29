```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["initContainers"][0]["name"]="{{.initName}}"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.initContainers[0].name}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` still used the legacy initContainer `legacy-init`. Recreating the Pod with initContainer `{{.initName}}` satisfies the boot-gate contract.
