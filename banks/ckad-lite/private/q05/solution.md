### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.containers[0].readinessProbe}'
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|initialDelaySeconds: 0|initialDelaySeconds: {{.delay}}|' /opt/course/ckad-q05-{{.pod}}.yaml && rm -f /opt/course/ckad-q05-{{.pod}}.yaml.bak
kubectl -n {{.namespace}} replace --force -f /opt/course/ckad-q05-{{.pod}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.containers[0].readinessProbe.initialDelaySeconds}'
```

**Root cause & fix:** `readinessProbe.initialDelaySeconds` was set to `0`, marking the container ready before startup completed. Updating it to `{{.delay}}` in place and recreating the Pod prevents premature traffic routing.
