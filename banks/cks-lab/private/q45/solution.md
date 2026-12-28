```bash
# 1. Inspect current mutable tag
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'

# 2. Pin to busybox:1.37 in manifest and live pod
sed -i.bak 's/busybox:latest/busybox:1.37/' /opt/course/cks-q45-tag.yaml && rm -f /opt/course/cks-q45-tag.yaml.bak
kubectl set image pod/{{.pod}} app=busybox:1.37 -n {{.namespace}}

# 3. Verify pinned tag
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'
```

**Root cause & fix:** Running `busybox:latest` breaks reproducibility and enables silent upstream drift. Pinning to `busybox:1.37` locks the workload to an audited version.
