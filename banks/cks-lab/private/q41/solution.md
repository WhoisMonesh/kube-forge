```bash
# 1. Inspect current plaintext env entry
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0]}{"\n"}'

# 2. Switch DB_PASSWORD to secretKeyRef and recreate the Pod
python3 -c '
p="/opt/course/cks-q41-db-secret.yaml"
t=open(p).read()
old="        - name: DB_PASSWORD\n          value: \"HARDCODED_PLAINTEXT_SECRET\"\n"
new="        - name: DB_PASSWORD\n          valueFrom:\n            secretKeyRef:\n              name: {{.secret}}\n              key: DB_PASSWORD\n"
assert old in t
open(p,"w").write(t.replace(old,new))
'
kubectl replace --force -f /opt/course/cks-q41-db-secret.yaml

# 3. Verify secretKeyRef binding
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0].valueFrom.secretKeyRef.name}{"\n"}'
```

**Root cause & fix:** Hardcoding `DB_PASSWORD` in pod YAML leaks credentials into manifests, API responses, and git history. Referencing `Secret/{{.secret}}` via `secretKeyRef` eliminates plaintext exposure.
