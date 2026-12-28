### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} describe secret {{.secret}}
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|LEGACY_TOKEN: "deprecated-rotate-me"|{{.key}}: "forge-rotated-secret-value"|' /opt/course/ckad-q03-{{.secret}}.yaml && rm -f /opt/course/ckad-q03-{{.secret}}.yaml.bak
kubectl apply -f /opt/course/ckad-q03-{{.secret}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get secret {{.secret}} -o jsonpath='{.data}'
```

**Root cause & fix:** Secret `{{.secret}}` still carried the deprecated `LEGACY_TOKEN` key instead of `{{.key}}`. Replacing the key in place inside the staged manifest and re-applying restores the required credential entry while preserving `APP_ENV` and `type: Opaque`.
