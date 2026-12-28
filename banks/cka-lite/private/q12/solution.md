```bash
# 1. Inspect current Service port mapping
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Update port and targetPort to named port http in place
sed -i.bak   -e 's/port: 9090/port: {{.port}}/'   -e 's/targetPort: 8081/targetPort: http/'   /opt/course/cka-q12-svc.yaml && rm -f /opt/course/cka-q12-svc.yaml.bak
kubectl apply -f /opt/course/cka-q12-svc.yaml

# 3. Verify Service port mapping
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.ports[0].port} -> {.spec.ports[0].targetPort}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` exposed port `9090` and targeted unlistening port `8081` instead of the backend's named port `http`. Updating both fields in `/opt/course/cka-q12-svc.yaml` and re-applying restores connectivity on `{{.port}}`.
