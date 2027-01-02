```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap07 && head -n 60 /opt/course/capstone/cap07/encryption-config.yaml

# 2. Apply surgical in-place fixes
printf '%s\n' 'apiVersion: apiserver.config.k8s.io/v1' 'kind: EncryptionConfiguration' 'resources:' '  - resources:' '      - secrets' '    providers:' '      - {{.provider}}:' '          keys:' '            - name: primary-key' '              secret: ZG9udHVzZXRoaXNrZXlpbnByb2R1Y3Rpb24xMjM0NTY=' '      - identity: {}' > /opt/course/capstone/cap07/encryption-config.yaml
sed -i.bak 's|ETCDCTL_API=2|ETCDCTL_API=3|g' /opt/course/capstone/cap07/etcd-backup.service && rm -f /opt/course/capstone/cap07/etcd-backup.service.bak
sed -i.bak 's|RETENTION=0d|RETENTION={{.retention}}|g' /opt/course/capstone/cap07/etcd-backup.service && rm -f /opt/course/capstone/cap07/etcd-backup.service.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap07/*
```

**Root cause & fix:** Putting `identity: {}` first wrote new Secrets in plaintext to etcd, and `ETCDCTL_API=2` with `RETENTION=0d` broke v3 snapshot lifecycle compliance.
