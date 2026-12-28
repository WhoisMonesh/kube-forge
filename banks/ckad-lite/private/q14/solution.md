### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.securityContext}'
```

### 2. Apply surgical fix
```bash
sed -i.bak -e 's|runAsNonRoot: false|runAsNonRoot: true|' -e 's|runAsUser: 0|runAsUser: {{.uid}}|' /opt/course/ckad-q14-{{.pod}}.yaml && rm -f /opt/course/ckad-q14-{{.pod}}.yaml.bak
kubectl -n {{.namespace}} replace --force -f /opt/course/ckad-q14-{{.pod}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.securityContext}'
```

**Root cause & fix:** `spec.securityContext` explicitly allowed root execution (`runAsNonRoot: false`, `runAsUser: 0`). Updating both fields to `true` and `{{.uid}}` and force-replacing the Pod enforces non-root execution.
