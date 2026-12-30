```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap04 && head -n 60 /opt/course/capstone/cap04/allow-frontend.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|tier: wrong-tier|tier: backend|g' /opt/course/capstone/cap04/allow-frontend.yaml && rm -f /opt/course/capstone/cap04/allow-frontend.yaml.bak
sed -i.bak 's|kubernetes.io/metadata.name: untrusted-ns|kubernetes.io/metadata.name: {{.frontend_ns}}|g' /opt/course/capstone/cap04/allow-frontend.yaml && rm -f /opt/course/capstone/cap04/allow-frontend.yaml.bak
sed -i.bak 's|port: 1234|port: {{.port}}|g' /opt/course/capstone/cap04/allow-frontend.yaml && rm -f /opt/course/capstone/cap04/allow-frontend.yaml.bak
sed -i.bak 's|protocol: TCP|protocol: UDP|g' /opt/course/capstone/cap04/egress-dns.yaml && rm -f /opt/course/capstone/cap04/egress-dns.yaml.bak
sed -i.bak 's|port: 5353|port: 53|g' /opt/course/capstone/cap04/egress-dns.yaml && rm -f /opt/course/capstone/cap04/egress-dns.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap04/*
```

**Root cause & fix:** The ingress policy selected `wrong-tier`, whitelisted `untrusted-ns`, and opened port `1234`, while DNS egress used `TCP/5353` instead of `UDP/53`.
