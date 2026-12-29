```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["tolerations"]=[{"key":"{{.taintKey}}","operator":"Equal","value":"{{.taintVal}}","effect":"NoSchedule"}]; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.tolerations[0].key}={.spec.tolerations[0].value}:{.spec.tolerations[0].effect}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` carried a mismatched toleration (`wrong-key`/`PreferNoSchedule`) and could not schedule onto dedicated tainted nodes. Replacing the Pod with the matching `{{.taintKey}}={{.taintVal}}:NoSchedule` toleration fixes scheduling.
