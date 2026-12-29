```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get service {{.svc}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["clusterIP"]="None"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.clusterIP}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` allocated static ClusterIP `10.43.100.10`. Recreating it with `clusterIP: None` turns it into a headless Service for stateful DNS discovery.
