```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap14 && head -n 60 /opt/course/capstone/cap14/deploy.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|path: /bad-health|path: /healthz|g' /opt/course/capstone/cap14/deploy.yaml && rm -f /opt/course/capstone/cap14/deploy.yaml.bak
sed -i.bak 's|subPath: wrong.conf|subPath: app.conf|g' /opt/course/capstone/cap14/deploy.yaml && rm -f /opt/course/capstone/cap14/deploy.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap14/*
```

**Root cause & fix:** Mismatched `subPath: wrong.conf` prevented the ConfigMap key `app.conf` from mounting cleanly while `/bad-health` failed readiness permanently.
