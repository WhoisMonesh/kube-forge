```bash
# 1. Diagnose live cluster state
kubectl get daemonset {{.ds}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].image}{"\n"}'

# 2. Fix live resource directly
kubectl patch daemonset {{.ds}} -n {{.namespace}} --type=merge -p '{"spec":{"template":{"spec":{"containers":[{"name":"agent","image":"busybox:1.37","command":["sh","-c","sleep 3600"]}]}}}}'

# 3. Verify live outcome
kubectl get daemonset {{.ds}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].image}{"\n"}'
```

**Root cause & fix:** `DaemonSet/{{.ds}}` referenced nonexistent image tag `busybox:does-not-exist-999`. Patching the container image to `busybox:1.37` restores node agents.
