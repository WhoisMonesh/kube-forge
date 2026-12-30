```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap12 && head -n 60 /opt/course/capstone/cap12/deploy.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|type: Unconfined|type: RuntimeDefault|g' /opt/course/capstone/cap12/deploy.yaml && rm -f /opt/course/capstone/cap12/deploy.yaml.bak
sed -i.bak 's|:latest|:v1.4.2|g' /opt/course/capstone/cap12/deploy.yaml && rm -f /opt/course/capstone/cap12/deploy.yaml.bak
sed -i.bak 's|"verifySignatures": false|"verifySignatures": true|g' /opt/course/capstone/cap12/verify-policy.json && rm -f /opt/course/capstone/cap12/verify-policy.json.bak
sed -i.bak 's|"blockCriticalCVEs": false|"blockCriticalCVEs": true|g' /opt/course/capstone/cap12/verify-policy.json && rm -f /opt/course/capstone/cap12/verify-policy.json.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap12/*
```

**Root cause & fix:** Unconfined seccomp, mutable `:latest` tag, and disabled signature/CVE admission gates exposed production to unverified supply-chain artifacts.
