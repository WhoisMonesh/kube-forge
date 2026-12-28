```bash
# 1. Inspect the failing pod image
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'

# 2. Update the image in-place on both manifest and live pod
sed -i.bak 's|nginx:does-not-exist-999|{{.image}}|' /opt/course/cka-q15-pod.yaml && rm -f /opt/course/cka-q15-pod.yaml.bak
kubectl set image pod/{{.pod}} web={{.image}} -n {{.namespace}}

# 3. Verify the image updated
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'
```

**Root cause & fix:** Release automation pushed an invalid tag (`nginx:does-not-exist-999`), triggering `ImagePullBackOff`. Updating the container image to `{{.image}}` in both the live pod and `/opt/course/cka-q15-pod.yaml` resolves the outage.
