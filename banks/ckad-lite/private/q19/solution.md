```bash
# 1. Diagnose: the kubelet kills the container after 3 failed checks, 5 seconds apart
kubectl get pods -n {{.namespace}}
kubectl get events -n {{.namespace}} --sort-by=.lastTimestamp
kubectl get deployment {{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].livenessProbe}{"\n"}'

# 2. Add a startupProbe with a budget of 5 x 18 = 90 seconds, leaving liveness alone
kubectl patch deployment {{.deploy}} -n {{.namespace}} --type=json -p '[{"op":"add","path":"/spec/template/spec/containers/0/startupProbe","value":{"httpGet":{"path":"{{.path}}","port":8080},"periodSeconds":5,"failureThreshold":18}}]'

# 3. Verify live outcome (the Pod needs about 40 seconds to warm up)
kubectl rollout status deployment/{{.deploy}} -n {{.namespace}} --timeout=120s
```

**Root cause & fix:** the `livenessProbe` allowed 5 x 3 = 15 seconds, while the application needs up to 60 to open its port, so the kubelet killed every container during warm-up. A `startupProbe` holds back the other probes until the first success and then never runs again. Raising `initialDelaySeconds` or `failureThreshold` on the liveness probe would also stop the loop, but it would slow down the detection of real hangs or break again on the next slower start.
