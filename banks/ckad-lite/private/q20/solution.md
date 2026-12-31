```bash
# 1. Diagnose: the ReplicaSet is refused, so there is no Pod to look at
kubectl get events -n {{.namespace}} --sort-by=.lastTimestamp
kubectl get namespace {{.namespace}} --show-labels

# 2. Bring the Pod template up to the restricted standard
kubectl patch deployment {{.deploy}} -n {{.namespace}} --type=json -p '[{"op":"add","path":"/spec/template/spec/securityContext","value":{"runAsNonRoot":true,"runAsUser":1000,"seccompProfile":{"type":"RuntimeDefault"}}},{"op":"add","path":"/spec/template/spec/containers/0/securityContext","value":{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}}]'

# 3. Verify live outcome
kubectl rollout status deployment/{{.deploy}} -n {{.namespace}} --timeout=90s
```

**Root cause & fix:** the namespace enforces the `restricted` Pod Security Standard and the Pod template set none of the required fields. Pod Security Admission rejects Pods, not Deployments, so the Deployment was accepted with only a warning and the refusal shows up on the ReplicaSet. `runAsNonRoot: true` alone would get the Pods admitted but not started, because the image defaults to root, so `runAsUser` is set too.
