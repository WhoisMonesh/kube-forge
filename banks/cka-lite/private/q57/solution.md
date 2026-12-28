```bash
# 1. Inspect current nodeAffinity key
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchExpressions[0].key}{"\n"}'

# 2. Fix nodeAffinity key in place and recreate the immutable Pod
sed -i.bak 's|nonexistent.kube-forge.io/os|kubernetes.io/os|' /opt/course/cka-q57-affinity.yaml && rm -f /opt/course/cka-q57-affinity.yaml.bak
kubectl replace --force -f /opt/course/cka-q57-affinity.yaml

# 3. Verify affinity key and pod phase
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.status.phase} {.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchExpressions[0].key}{"\n"}'
```

**Root cause & fix:** Required `nodeAffinity` referenced `nonexistent.kube-forge.io/os`, so no node matched. Replacing the key with `kubernetes.io/os` and recreating the Pod restores scheduling.
