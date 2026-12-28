```bash
# 1. Inspect current priorityClassName
grep -n "priorityClassName" /opt/course/cka-q40-crit-pod.yaml || true

# 2. Update priorityClassName in place and replace the immutable Pod
sed -i.bak 's/priorityClassName: default-low/priorityClassName: system-cluster-critical/' /opt/course/cka-q40-crit-pod.yaml && rm -f /opt/course/cka-q40-crit-pod.yaml.bak
kubectl replace --force -f /opt/course/cka-q40-crit-pod.yaml

# 3. Verify updated PriorityClass on the pod
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.priorityClassName}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` referenced `default-low`, leaving it vulnerable to preemption. Replacing it with `priorityClassName: system-cluster-critical` ensures kube-scheduler and kubelet prioritize keeping it running.
