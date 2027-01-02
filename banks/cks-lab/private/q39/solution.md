```bash
# 1. Inspect current pod and container securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='podSC={.spec.securityContext} ctrSC={.spec.containers[0].securityContext}{"\n"}'

# 2. Recreate Pod with all five restricted hardening controls enabled
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["securityContext"]={"runAsNonRoot":True,"seccompProfile":{"type":"RuntimeDefault"}}; o["spec"]["containers"][0]["securityContext"]={"runAsNonRoot":True,"readOnlyRootFilesystem":True,"allowPrivilegeEscalation":False,"capabilities":{"drop":["ALL"]}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify all five security controls
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='seccomp={.spec.securityContext.seccompProfile.type} ctrSC={.spec.containers[0].securityContext}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` violated five Restricted Pod Security standards (`runAsNonRoot`, `readOnlyRootFilesystem`, `allowPrivilegeEscalation`, `capabilities.drop`, and `seccompProfile`). Replacing the Pod with all five controls enforced brings it into PCI compliance.
