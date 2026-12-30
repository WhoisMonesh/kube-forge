```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap02 && head -n 60 /opt/course/capstone/cap02/gateway.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|protocol: HTTP|protocol: HTTPS|g' /opt/course/capstone/cap02/gateway.yaml && rm -f /opt/course/capstone/cap02/gateway.yaml.bak
sed -i.bak 's|name: expired-edge-cert|name: prod-edge-tls|g' /opt/course/capstone/cap02/gateway.yaml && rm -f /opt/course/capstone/cap02/gateway.yaml.bak
sed -i.bak 's|name: staging-gw|name: prod-gw|g' /opt/course/capstone/cap02/httproute.yaml && rm -f /opt/course/capstone/cap02/httproute.yaml.bak
sed -i.bak 's|port: 9999|port: {{.port}}|g' /opt/course/capstone/cap02/httproute.yaml && rm -f /opt/course/capstone/cap02/httproute.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap02/*
```

**Root cause & fix:** The Gateway listener dropped TLS protocol down to `HTTP` with an expired certificate ref, while `HTTPRoute` attached to `staging-gw` and pointed to dead backend port `9999` instead of `{{.port}}`.
