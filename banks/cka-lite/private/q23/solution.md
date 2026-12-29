```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["nodeSelector"]={"kubernetes.io/os":"linux"}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.status.phase} {.spec.nodeSelector.kubernetes\.io/os}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` stayed `Pending` due to an unschedulable `nodeSelector` (`nonexistent-tpu-v9`). Replacing it with `kubernetes.io/os: linux` lets the scheduler place the pod immediately.
