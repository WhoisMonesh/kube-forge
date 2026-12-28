```bash
# 1. Inspect dropped capabilities
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].securityContext.capabilities.drop}{"\n"}'

# 2. Drop ALL capabilities and re-apply
sed -i.bak 's/- MKNOD/- ALL/' /opt/course/cks-q32-drop-all.yaml && rm -f /opt/course/cks-q32-drop-all.yaml.bak
kubectl apply -f /opt/course/cks-q32-drop-all.yaml

# 3. Verify updated capabilities
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].securityContext.capabilities.drop[0]}{"\n"}'
```

**Root cause & fix:** Dropping only `MKNOD` left numerous powerful capabilities enabled. Dropping `ALL` minimizes kernel attack surface inside container processes.
