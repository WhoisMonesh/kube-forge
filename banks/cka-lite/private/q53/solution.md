```bash
# 1. Confirm DaemonSet is currently missing and inspect manifest
kubectl get daemonset {{.ds}} -n {{.namespace}} 2>&1 || true
head -n 15 /opt/course/cka-q53-daemonset.yaml

# 2. Deploy the staged DaemonSet manifest
kubectl apply -f /opt/course/cka-q53-daemonset.yaml

# 3. Verify DaemonSet exists
kubectl get daemonset {{.ds}} -n {{.namespace}}
```

**Root cause & fix:** The node logging DaemonSet manifest was reviewed and staged on disk but never applied to `{{.namespace}}`. Applying `/opt/course/cka-q53-daemonset.yaml` deploys the agent onto cluster nodes.
