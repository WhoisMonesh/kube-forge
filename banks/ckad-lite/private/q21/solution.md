```bash
# 1. Diagnose: the selector matches the web Pod and the worker Pod
kubectl get service {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.selector}{"\n"}'
kubectl get pods -n {{.namespace}} -o wide --show-labels
kubectl get endpoints {{.svc}} -n {{.namespace}}

# 2. Narrow the selector to the web Pods
kubectl patch service {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"selector":{"app":"{{.svc}}","component":"web"}}}'

# 3. Verify live outcome
kubectl exec -n {{.namespace}} pod/client -- sh -c 'for i in 1 2 3 4 5 6 7 8 9 10; do wget -qO- -T 2 http://{{.svc}} || exit 1; done'
```

**Root cause & fix:** `Service/{{.svc}}` selected `app: {{.svc}}`, a label the new worker shares. The worker has no readiness probe, so it counts as ready, joined the endpoints and refused its share of the connections. Adding `component: web` to the selector leaves only Pods that serve HTTP. A Service with endpoints is not always a Service with the right endpoints.
