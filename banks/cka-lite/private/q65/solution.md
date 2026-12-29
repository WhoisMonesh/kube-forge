```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0]["volumeMounts"][0]["mountPath"]="/data"; o["spec"]["volumes"][0]["persistentVolumeClaim"]["claimName"]="{{.pvc}}"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].volumeMounts[0].mountPath} {.spec.volumes[0].persistentVolumeClaim.claimName}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` referenced `wrong-pvc` and mounted `/wrong-data`. Recreating it with `{{.pvc}}` mounted at `/data` restores persistent storage.
