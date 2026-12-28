### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get pod {{.pod}} --show-labels
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|tier: unclassified|tier: {{.tier}}|' /opt/course/ckad-q13-{{.pod}}.yaml && rm -f /opt/course/ckad-q13-{{.pod}}.yaml.bak
kubectl apply -f /opt/course/ckad-q13-{{.pod}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.metadata.labels.tier}'
```

**Root cause & fix:** Pod `{{.pod}}` carried the placeholder label `tier: unclassified`. Updating the label in the staged manifest to `tier: {{.tier}}` and re-applying aligns it with selectors.
