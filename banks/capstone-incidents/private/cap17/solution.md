```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap17 && head -n 60 /opt/course/capstone/cap17/deployment.yaml

# 2. Apply surgical in-place fixes
sed -i.bak '/memory:/s/16Mi/256Mi/' /opt/course/capstone/cap17/deployment.yaml && rm -f /opt/course/capstone/cap17/deployment.yaml.bak
sed -i.bak 's|pods: "1"|pods: "20"|g' /opt/course/capstone/cap17/quota.yaml && rm -f /opt/course/capstone/cap17/quota.yaml.bak
sed -i.bak '/limits\.memory:/s/128Mi/8Gi/' /opt/course/capstone/cap17/quota.yaml && rm -f /opt/course/capstone/cap17/quota.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap17/*
```

**Root cause & fix:** An undersized `16Mi` limit triggered OOMKills while the namespace quota capped pods at `1` and memory at `128Mi`, blocking rolling updates.
