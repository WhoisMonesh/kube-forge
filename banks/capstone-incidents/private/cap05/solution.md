```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap05 && head -n 60 /opt/course/capstone/cap05/kube-apiserver.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|127.0.0.1:2399|127.0.0.1:{{.etcd_port}}|g' /opt/course/capstone/cap05/kube-apiserver.yaml && rm -f /opt/course/capstone/cap05/kube-apiserver.yaml.bak
sed -i.bak 's|--anonymous-auth=true|--anonymous-auth=false|g' /opt/course/capstone/cap05/kube-apiserver.yaml && rm -f /opt/course/capstone/cap05/kube-apiserver.yaml.bak
sed -i.bak 's|--authorization-mode=AlwaysAllow|--authorization-mode=Node,RBAC|g' /opt/course/capstone/cap05/kube-apiserver.yaml && rm -f /opt/course/capstone/cap05/kube-apiserver.yaml.bak
sed -i.bak 's|"keyMode": "0644"|"keyMode": "0600"|g' /opt/course/capstone/cap05/pki-audit.json && rm -f /opt/course/capstone/cap05/pki-audit.json.bak
sed -i.bak 's|"owner": "nobody:nogroup"|"owner": "root:root"|g' /opt/course/capstone/cap05/pki-audit.json && rm -f /opt/course/capstone/cap05/pki-audit.json.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap05/*
```

**Root cause & fix:** The static pod pointed to wrong etcd port `2399`, left anonymous auth and `AlwaysAllow` enabled, and the rotated PKI key metadata recorded world-readable permissions.
