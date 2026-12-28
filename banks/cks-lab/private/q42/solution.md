```bash
# 1. Inspect current Linux capabilities
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.capabilities}{"\n"}'

# 2. Drop ALL and grant only NET_BIND_SERVICE, then recreate Pod
sed -i.bak   -e 's/- NET_RAW/- ALL/'   -e 's/- SYS_ADMIN/- NET_BIND_SERVICE/'   /opt/course/cks-q42-nbs.yaml && rm -f /opt/course/cks-q42-nbs.yaml.bak
kubectl replace --force -f /opt/course/cks-q42-nbs.yaml

# 3. Verify updated capabilities
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.capabilities}{"\n"}'
```

**Root cause & fix:** Granting `SYS_ADMIN` provides near-root host privileges inside containers. Dropping `ALL` and adding back only `NET_BIND_SERVICE` allows binding low ports without exposing dangerous syscalls.
