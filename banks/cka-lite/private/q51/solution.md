```bash
# 1. Inspect current session affinity
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.sessionAffinity}{"\n"}'

# 2. Enable ClientIP session affinity in place and re-apply
sed -i.bak 's/sessionAffinity: None/sessionAffinity: ClientIP/' /opt/course/cka-q51-affinity.yaml && rm -f /opt/course/cka-q51-affinity.yaml.bak
kubectl apply -f /opt/course/cka-q51-affinity.yaml

# 3. Verify updated Service affinity
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.sessionAffinity}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` used `sessionAffinity: None`, scattering repeat requests across replicas. Switching to `ClientIP` pins client traffic consistently to the same backend pod.
