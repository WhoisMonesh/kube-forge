```bash
# 1. Inspect current ConfigMap value and mountPath
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.data.greeting}{"\n"}'
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'

# 2. Fix greeting and mountPath in place, apply ConfigMap and replace Pod
sed -i.bak   -e 's/greeting: goodbye/greeting: hello/'   -e 's|mountPath: /etc/wrong-cfg|mountPath: /etc/cfg|'   /opt/course/cka-q62-cm-vol.yaml && rm -f /opt/course/cka-q62-cm-vol.yaml.bak
kubectl replace --force -f /opt/course/cka-q62-cm-vol.yaml

# 3. Verify ConfigMap data and Pod mountPath
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.data.greeting}{"\n"}'
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** `ConfigMap/{{.cm}}` contained `goodbye` instead of `hello`, and `Pod/{{.pod}}` mounted it at `/etc/wrong-cfg`. Updating both fields and force-replacing the resources puts the expected config at `/etc/cfg`.
