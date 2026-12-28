### DR Review: DR-116 — Broken etcd Snapshot Restore Runbook

Our disaster-recovery runbook at `{{.outFile}}` failed a tabletop drill. It still uses the deprecated `etcdctl` restore verb, points to a stale snapshot path, and omits the required `--data-dir` restoration flag.

- **Runbook script:** `{{.outFile}}`
- **Verified snapshot path:** `{{.snapshot}}`
- **Required restore output dir:** `/var/lib/etcd-restored`

**Acceptance criteria:**
- Update `{{.outFile}}` in place to invoke `etcdutl snapshot restore` (not `etcdctl`).
- Reference the verified snapshot `{{.snapshot}}` and pass `--data-dir=/var/lib/etcd-restored`.
- Keep the bash header, `set -euo pipefail`, and full runbook structure intact.
