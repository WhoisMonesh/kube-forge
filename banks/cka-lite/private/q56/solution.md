```bash
# 1. Diagnose live cluster state
kubectl get statefulset {{.sts}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete statefulset {{.sts}} -n {{.namespace}} --ignore-not-found
printf '%s\n' '{"apiVersion":"apps/v1","kind":"StatefulSet","metadata":{"name":"{{.sts}}","namespace":"{{.namespace}}"},"spec":{"serviceName":"{{.sts}}-svc","replicas":1,"selector":{"matchLabels":{"app":"{{.sts}}"}},"template":{"metadata":{"labels":{"app":"{{.sts}}"}},"spec":{"containers":[{"name":"store","image":"nginx:1.27-alpine","ports":[{"containerPort":80}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"64Mi"}}}]}}}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get statefulset {{.sts}} -n {{.namespace}} -o jsonpath='{.spec.serviceName}{"\n"}'
```

**Root cause & fix:** `StatefulSet/{{.sts}}` referenced `wrong-headless-svc`. Recreating it with `serviceName: {{.sts}}-svc` restores stable DNS names.
