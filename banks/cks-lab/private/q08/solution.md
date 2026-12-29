```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'

# 2. Fix live resource directly
kubectl set image pod/{{.pod}} app=nginx@sha256:0000000000000000000000000000000000000000000000000000000000000001 -n {{.namespace}}

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran mutable tag `nginx:latest`. Pinning the container image to an immutable SHA-256 digest guarantees supply-chain integrity.
