```bash
# 1. Inspect failing readiness probe path
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].readinessProbe.httpGet.path}{"\n"}'

# 2. Fix readiness probe path to / and recreate the Pod
sed -i.bak 's|path: /broken-ready|path: /|' /opt/course/cks-q56-agent.yaml && rm -f /opt/course/cks-q56-agent.yaml.bak
kubectl replace --force -f /opt/course/cks-q56-agent.yaml

# 3. Verify updated probe path
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].readinessProbe.httpGet.path}{"\n"}'
```

**Root cause & fix:** Probing `/broken-ready` returned 404 and kept the security agent out of rotation. Updating the path to `/` restores healthy readiness signaling.
