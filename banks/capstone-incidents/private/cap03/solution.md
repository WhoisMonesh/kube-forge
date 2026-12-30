```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap03 && head -n 60 /opt/course/capstone/cap03/Corefile

# 2. Apply surgical in-place fixes
sed -i.bak 's|forward . 127.0.0.1|forward . {{.upstream}}|g' /opt/course/capstone/cap03/Corefile && rm -f /opt/course/capstone/cap03/Corefile.bak
sed -i.bak '/replicas:/s/0/2/' /opt/course/capstone/cap03/coredns-deploy.yaml && rm -f /opt/course/capstone/cap03/coredns-deploy.yaml.bak
sed -i.bak 's|port: 9099|port: 8080|g' /opt/course/capstone/cap03/coredns-deploy.yaml && rm -f /opt/course/capstone/cap03/coredns-deploy.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap03/*
```

**Root cause & fix:** CoreDNS forwarded queries to `127.0.0.1` (triggering a forwarding loop), was scaled to `0` replicas, and checked liveness on wrong port `9099` instead of `8080`.
