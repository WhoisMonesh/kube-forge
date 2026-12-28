### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.initContainers[*].name}'
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|name: legacy-init|name: {{.initName}}|' /opt/course/ckad-q08-{{.pod}}.yaml && rm -f /opt/course/ckad-q08-{{.pod}}.yaml.bak
kubectl -n {{.namespace}} replace --force -f /opt/course/ckad-q08-{{.pod}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.initContainers[0].name}'
```

**Root cause & fix:** Pod `{{.pod}}` used the deprecated initContainer name `legacy-init`. Updating it to `{{.initName}}` in place and force-replacing the Pod brings it into compliance while preserving the shared `/work` volume.
