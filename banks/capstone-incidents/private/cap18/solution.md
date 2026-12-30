```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap18 && head -n 60 /opt/course/capstone/cap18/hpa.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|name: old-search-v0|name: {{.app}}|g' /opt/course/capstone/cap18/hpa.yaml && rm -f /opt/course/capstone/cap18/hpa.yaml.bak
sed -i.bak 's|minReplicas: 1|minReplicas: 2|g' /opt/course/capstone/cap18/hpa.yaml && rm -f /opt/course/capstone/cap18/hpa.yaml.bak
sed -i.bak 's|maxReplicas: 1|maxReplicas: {{.max}}|g' /opt/course/capstone/cap18/hpa.yaml && rm -f /opt/course/capstone/cap18/hpa.yaml.bak
sed -i.bak 's|averageUtilization: 5|averageUtilization: 70|g' /opt/course/capstone/cap18/hpa.yaml && rm -f /opt/course/capstone/cap18/hpa.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap18/*
```

**Root cause & fix:** HPA watched nonexistent Deployment `old-search-v0`, capped scaling at `1` replica, and used a 5% CPU threshold causing thrashing.
