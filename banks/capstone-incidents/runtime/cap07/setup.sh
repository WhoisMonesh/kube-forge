#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap07
cat <<'KF_EOF_CAP07' > /opt/course/capstone/cap07/encryption-config.yaml
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources:
      - secrets
    providers:
      - identity: {}
      - {{.provider}}:
          keys:
            - name: primary-key
              secret: ZG9udHVzZXRoaXNrZXlpbnByb2R1Y3Rpb24xMjM0NTY=
KF_EOF_CAP07
cat <<'KF_EOF_CAP07' > /opt/course/capstone/cap07/etcd-backup.service
[Unit]
Description=Nightly etcd snapshot backup

[Service]
Type=oneshot
Environment=ETCDCTL_API=2
Environment=RETENTION=0d
ExecStart=/usr/local/bin/etcdutl snapshot save /var/backups/etcd/snap.db
KF_EOF_CAP07
