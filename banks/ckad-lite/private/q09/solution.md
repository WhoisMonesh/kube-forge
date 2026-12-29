```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["initContainers"][0]["restartPolicy"]="Always"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.initContainers[0].restartPolicy}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran `log-shipper` with `restartPolicy: Never`, so it exited before the app stayed up. Setting `restartPolicy: Always` turns it into a native Kubernetes sidecar.
