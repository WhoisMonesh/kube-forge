```bash
# 1. Diagnose live cluster state
kubectl get statefulset {{.sts}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get statefulset {{.sts}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["serviceName"]="{{.sts}}-svc"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get statefulset {{.sts}} -n {{.namespace}} -o jsonpath='{.spec.serviceName}{"\n"}'
```

**Root cause & fix:** `StatefulSet/{{.sts}}` referenced `wrong-headless-svc`. Recreating it with `serviceName: {{.sts}}-svc` restores stable DNS names.
