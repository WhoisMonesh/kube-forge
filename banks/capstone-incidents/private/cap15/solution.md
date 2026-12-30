```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap15 && head -n 60 /opt/course/capstone/cap15/values-prod.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|replicaCount: 1|replicaCount: {{.replicas}}|g' /opt/course/capstone/cap15/values-prod.yaml && rm -f /opt/course/capstone/cap15/values-prod.yaml.bak
sed -i.bak 's|enabled: false|enabled: true|g' /opt/course/capstone/cap15/values-prod.yaml && rm -f /opt/course/capstone/cap15/values-prod.yaml.bak
sed -i.bak '/memory:/s/64Mi/512Mi/' /opt/course/capstone/cap15/values-prod.yaml && rm -f /opt/course/capstone/cap15/values-prod.yaml.bak
sed -i.bak 's|namespace: staging|namespace: {{.env}}|g' /opt/course/capstone/cap15/kustomization.yaml && rm -f /opt/course/capstone/cap15/kustomization.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap15/*
```

**Root cause & fix:** Production Helm overrides deployed 1 under-provisioned replica without TLS, and Kustomize pushed manifests into `staging` instead of `{{.env}}`.
