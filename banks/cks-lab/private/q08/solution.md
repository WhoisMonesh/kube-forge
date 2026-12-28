```bash
# 1. Inspect current mutable image reference
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'

# 2. Pin the image to its immutable sha256 digest in place
sed -i.bak 's|nginx:latest|nginx@sha256:6af79ae5de407283dcea8b00d5c37ace95449fd58a2b0d2112319c6b050b2994|' /opt/course/cks-q08-digest.yaml && rm -f /opt/course/cks-q08-digest.yaml.bak
kubectl set image pod/{{.pod}} app=nginx@sha256:6af79ae5de407283dcea8b00d5c37ace95449fd58a2b0d2112319c6b050b2994 -n {{.namespace}}

# 3. Verify digest pinning
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'
```

**Root cause & fix:** Mutable tags like `:latest` can be overwritten silently in registries. Pinning the image by immutable `@sha256:` digest guarantees deterministic, tamper-evident deployments.
