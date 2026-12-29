```bash
# 1. Diagnose live cluster state
kubectl get crd {{.plural}}.{{.group}} -o yaml

# 2. Fix live resource directly
kubectl get crd {{.plural}}.{{.group}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["scope"]="Namespaced"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get crd {{.plural}}.{{.group}} -o jsonpath='{.spec.scope}{"\n"}'
```

**Root cause & fix:** `CustomResourceDefinition/{{.plural}}.{{.group}}` was registered with `Cluster` scope instead of `Namespaced`. Recreating the CRD with `scope: Namespaced` isolates custom resources per tenant namespace.
