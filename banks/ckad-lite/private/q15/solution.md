```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get service {{.svc}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["clusterIP"]="None"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.clusterIP}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` allocated a virtual ClusterIP. Because `clusterIP` is immutable, recreating it with `clusterIP: None` turns it into a headless Service for stateful DNS discovery.
