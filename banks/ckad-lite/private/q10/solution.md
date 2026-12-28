### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get sa {{.sa}} -o yaml
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|automountServiceAccountToken: true|automountServiceAccountToken: false|' /opt/course/ckad-q10-{{.sa}}.yaml && rm -f /opt/course/ckad-q10-{{.sa}}.yaml.bak
kubectl apply -f /opt/course/ckad-q10-{{.sa}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get sa {{.sa}} -o jsonpath='{.automountServiceAccountToken}'
```

**Root cause & fix:** `automountServiceAccountToken` was explicitly enabled (`true`), exposing bearer tokens to workloads that do not require API access. Setting it to `false` reduces credential exposure.
