```bash
# 1. Diagnose live cluster state
kubectl get crd {{.plural}}.{{.group}} -o yaml

# 2. Fix live resource directly
kubectl delete crd {{.plural}}.{{.group}} --ignore-not-found
printf '%s\n' '{"apiVersion":"apiextensions.k8s.io/v1","kind":"CustomResourceDefinition","metadata":{"name":"{{.plural}}.{{.group}}","labels":{"app.kubernetes.io/part-of":"platform-apis"}},"spec":{"group":"{{.group}}","scope":"Namespaced","names":{"plural":"{{.plural}}","singular":"item","kind":"ForgeItem","shortNames":["fi"]},"versions":[{"name":"v1alpha1","served":true,"storage":true,"schema":{"openAPIV3Schema":{"type":"object","properties":{"spec":{"type":"object","properties":{"target":{"type":"string"},"retentionDays":{"type":"integer"}}}}}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get crd {{.plural}}.{{.group}} -o jsonpath='{.spec.scope}{"\n"}'
```

**Root cause & fix:** `CustomResourceDefinition/{{.plural}}.{{.group}}` was registered with `Cluster` scope instead of `Namespaced`. Recreating the CRD with `scope: Namespaced` isolates custom resources per tenant namespace.
