### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} describe networkpolicy {{.policy}}
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|role: untrusted|role: {{.role}}|' /opt/course/ckad-q16-{{.policy}}.yaml && rm -f /opt/course/ckad-q16-{{.policy}}.yaml.bak
kubectl apply -f /opt/course/ckad-q16-{{.policy}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get networkpolicy {{.policy}} -o jsonpath='{.spec.ingress[0].from[0].podSelector.matchLabels.role}'
```

**Root cause & fix:** NetworkPolicy `{{.policy}}` permitted ingress from `role: untrusted` instead of `role: {{.role}}`. Updating the `from` podSelector in place and re-applying restores strict microservice ingress segmentation.
