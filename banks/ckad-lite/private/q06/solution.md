### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} describe job {{.job}}
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|completions: 1|completions: {{.completions}}|' /opt/course/ckad-q06-{{.job}}.yaml && rm -f /opt/course/ckad-q06-{{.job}}.yaml.bak
kubectl -n {{.namespace}} delete job {{.job}} --ignore-not-found
kubectl apply -f /opt/course/ckad-q06-{{.job}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get job {{.job}} -o jsonpath='{.spec.completions}'
```

**Root cause & fix:** `spec.completions` was left at `1` instead of `{{.completions}}`. Because `spec.completions` is immutable on an existing Job, updating the staged manifest, deleting the old Job, and re-applying launches the full batch run.
