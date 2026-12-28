### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get configmap {{.configmap}} -o yaml
grep -n "{{.envKey}}" /opt/course/ckad-q01-{{.configmap}}.yaml
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|{{.envKey}}: "debug-legacy"|{{.envKey}}: "{{.envVal}}"|' /opt/course/ckad-q01-{{.configmap}}.yaml && rm -f /opt/course/ckad-q01-{{.configmap}}.yaml.bak
kubectl apply -f /opt/course/ckad-q01-{{.configmap}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get configmap {{.configmap}} -o jsonpath='{.data.{{.envKey}}}'
```

**Root cause & fix:** ConfigMap `{{.configmap}}` held the legacy setting `debug-legacy` for `{{.envKey}}`. Updating the staged manifest in place and re-applying restores the required value `{{.envVal}}` while keeping all sibling keys intact.
