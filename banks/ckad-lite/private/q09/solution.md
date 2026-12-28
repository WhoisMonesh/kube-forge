### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.initContainers[0]}'
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|restartPolicy: Never|restartPolicy: Always|' /opt/course/ckad-q09-{{.pod}}.yaml && rm -f /opt/course/ckad-q09-{{.pod}}.yaml.bak
kubectl -n {{.namespace}} replace --force -f /opt/course/ckad-q09-{{.pod}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.initContainers[0].restartPolicy}'
```

**Root cause & fix:** A long-running initContainer without `restartPolicy: Always` blocks main container startup indefinitely. Setting `restartPolicy: Always` on `log-shipper` turns it into a native Kubernetes sidecar container.
