```bash
# 1. Inspect the drifted DR runbook
cat {{.outFile}}

# 2. Surgically update the tool, snapshot path, and data-dir flag
sed -i.bak   -e 's|SNAPSHOT="/tmp/stale-backup.db"|SNAPSHOT="{{.snapshot}}"|'   -e 's|DATA_DIR=""|DATA_DIR="/var/lib/etcd-restored"|'   -e 's|etcdctl --write-out=table snapshot restore "\$SNAPSHOT"|etcdutl snapshot restore "$SNAPSHOT" --data-dir="$DATA_DIR"|'   {{.outFile}} && rm -f {{.outFile}}.bak
chmod +x {{.outFile}}

# 3. Verify updated runbook syntax and flags
bash -n {{.outFile}} && grep -n "etcdutl\|SNAPSHOT\|DATA_DIR" {{.outFile}} || true
```

**Root cause & fix:** The runbook used the deprecated `etcdctl` command, a stale snapshot path (`/tmp/stale-backup.db`), and an empty `--data-dir`. Updating it in place to `etcdutl snapshot restore` with `{{.snapshot}}` and `--data-dir=/var/lib/etcd-restored` makes the DR procedure valid.
