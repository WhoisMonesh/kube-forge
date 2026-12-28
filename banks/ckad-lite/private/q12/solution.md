### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get deployment {{.deploy}} -o jsonpath='{.spec.strategy}'
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|maxUnavailable: 100%|maxUnavailable: {{.maxUnavail}}|' /opt/course/ckad-q12-{{.deploy}}.yaml && rm -f /opt/course/ckad-q12-{{.deploy}}.yaml.bak
kubectl apply -f /opt/course/ckad-q12-{{.deploy}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get deployment {{.deploy}} -o jsonpath='{.spec.strategy.rollingUpdate.maxUnavailable}'
```

**Root cause & fix:** `maxUnavailable: 100%` allowed all replicas to terminate simultaneously during a rollout. Setting `maxUnavailable` to `{{.maxUnavail}}` in place enforces the availability budget during updates.
