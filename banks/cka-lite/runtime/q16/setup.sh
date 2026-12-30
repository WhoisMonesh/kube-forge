#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course "$(dirname "{{.snapshot}}")"
if [ ! -f "{{.snapshot}}" ]; then
  printf 'kube-forge-etcd-snapshot-fixture\n' > "{{.snapshot}}"
fi
cat <<'EOF' > {{.outFile}}
#!/usr/bin/env bash
set -euo pipefail

# Disaster recovery runbook — etcd snapshot restore
# WARNING: verify SNAPSHOT and DATA_DIR before execution
SNAPSHOT="/tmp/stale-backup.db"
DATA_DIR=""

etcdctl --write-out=table snapshot restore "$SNAPSHOT"
EOF
chmod +x {{.outFile}}
