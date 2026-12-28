### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get svc {{.svc}} -o jsonpath='{.spec.clusterIP}'
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|clusterIP: 10.43.100.10|clusterIP: None|' /opt/course/ckad-q15-{{.svc}}.yaml && rm -f /opt/course/ckad-q15-{{.svc}}.yaml.bak
kubectl -n {{.namespace}} delete svc {{.svc}} --ignore-not-found
kubectl apply -f /opt/course/ckad-q15-{{.svc}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get svc {{.svc}} -o jsonpath='{.spec.clusterIP}'
```

**Root cause & fix:** A fixed `clusterIP` (`10.43.100.10`) prevents DNS from returning individual pod A records. Because `clusterIP` is immutable, changing it to `None` in the manifest, deleting the old Service, and re-applying converts it into a headless Service.
