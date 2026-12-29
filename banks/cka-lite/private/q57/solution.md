```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["affinity"]={"nodeAffinity":{"requiredDuringSchedulingIgnoredDuringExecution":{"nodeSelectorTerms":[{"matchExpressions":[{"key":"kubernetes.io/os","operator":"In","values":["linux"]}]}]}}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.status.phase} {.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchExpressions[0].key}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` was blocked by an unmatchable nodeAffinity key (`nonexistent.kube-forge.io`). Replacing the Pod with `kubernetes.io/os In [linux]` restores scheduling.
