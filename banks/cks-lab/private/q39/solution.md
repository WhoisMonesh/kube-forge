```bash
# 1. Inspect current pod and container securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='podSC={.spec.securityContext} ctrSC={.spec.containers[0].securityContext}{"\n"}'

# 2. Recreate Pod with all five restricted hardening controls enabled
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}","compliance":"pci"}},"spec":{"securityContext":{"runAsNonRoot":true,"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"payment","image":"nginx:1.27-alpine","securityContext":{"runAsNonRoot":true,"readOnlyRootFilesystem":true,"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}}]}}' | kubectl apply -f -

# 3. Verify all five security controls
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='seccomp={.spec.securityContext.seccompProfile.type} ctrSC={.spec.containers[0].securityContext}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` violated five Restricted Pod Security standards (`runAsNonRoot`, `readOnlyRootFilesystem`, `allowPrivilegeEscalation`, `capabilities.drop`, and `seccompProfile`). Replacing the Pod with all five controls enforced brings it into PCI compliance.
