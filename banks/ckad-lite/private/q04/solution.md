### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} describe pod {{.pod}}
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|path: /wrong-health-endpoint|path: {{.path}}|' /opt/course/ckad-q04-{{.pod}}.yaml && rm -f /opt/course/ckad-q04-{{.pod}}.yaml.bak
kubectl -n {{.namespace}} replace --force -f /opt/course/ckad-q04-{{.pod}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.containers[0].livenessProbe.httpGet.path}'
```

**Root cause & fix:** Pod `{{.pod}}` was configured to probe `/wrong-health-endpoint`. Updating `livenessProbe.httpGet.path` in the staged manifest to `{{.path}}` and force-replacing the immutable Pod restores the required health probe spec.
