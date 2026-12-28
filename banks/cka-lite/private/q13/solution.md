```bash
# 1. Inspect current pod tolerations
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.tolerations}{"\n"}'

# 2. Update toleration key, value, and effect in place and recreate the pod
sed -i.bak   -e 's/key: wrong-key/key: {{.taintKey}}/'   -e 's/value: wrong-val/value: {{.taintVal}}/'   -e 's/effect: PreferNoSchedule/effect: NoSchedule/'   /opt/course/cka-q13-toleration.yaml && rm -f /opt/course/cka-q13-toleration.yaml.bak
kubectl replace --force -f /opt/course/cka-q13-toleration.yaml

# 3. Verify toleration spec
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.tolerations[0].key}={.spec.tolerations[0].value}:{.spec.tolerations[0].effect}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` tolerated `wrong-key=wrong-val:PreferNoSchedule`, so it could not run on nodes tainted with `{{.taintKey}}={{.taintVal}}:NoSchedule`. Updating the toleration fields and force-replacing the Pod fixes scheduling compatibility.
