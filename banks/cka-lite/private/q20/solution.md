```bash
# 1. Inspect current Service port mapping
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Update targetPort in place and re-apply
sed -i.bak 's/targetPort: 9999/targetPort: 8080/' /opt/course/cka-q20-svc-port.yaml && rm -f /opt/course/cka-q20-svc-port.yaml.bak
kubectl apply -f /opt/course/cka-q20-svc-port.yaml

# 3. Verify updated targetPort
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.ports[0].targetPort}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` pointed `targetPort` at `9999` instead of the backend's listening port `8080`. Updating `targetPort` to `8080` in `/opt/course/cka-q20-svc-port.yaml` and re-applying restores backend routing.
