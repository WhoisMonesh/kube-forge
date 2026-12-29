```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["volumes"][0]["emptyDir"]["sizeLimit"]="64Mi"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.volumes[0].emptyDir.sizeLimit}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` set an unbounded `10Gi` emptyDir `sizeLimit`. Replacing it with `64Mi` caps ephemeral disk consumption.
