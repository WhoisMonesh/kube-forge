```bash
# 1. Inspect current container securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'

# 2. Harden rootfs, privilege escalation, and capabilities in place
sed -i.bak   -e 's/readOnlyRootFilesystem: false/readOnlyRootFilesystem: true/'   -e 's/allowPrivilegeEscalation: true/allowPrivilegeEscalation: false/'   -e 's/- NET_RAW/- ALL/'   /opt/course/cks-q04-caps-ro.yaml && rm -f /opt/course/cks-q04-caps-ro.yaml.bak
kubectl replace --force -f /opt/course/cks-q04-caps-ro.yaml

# 3. Verify hardened securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'
```

**Root cause & fix:** Container `app` allowed writable rootfs writes, privilege escalation, and retained default Linux capabilities. Hardening all three controls reduces container breakout impact.
