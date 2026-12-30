**Where to look:** Check `Troubleshooting` task **Troubleshooting: Document etcd Restore Command**. Inspect staged file(s): `{{.outFile}}` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat {{.outFile}}`
---
**Fix strategy:** The runbook used the deprecated `etcdctl` command, a stale snapshot path (`/tmp/stale-backup.db`), and an empty `--data-dir`. Updating it in place to `etcdutl snapshot restore` with `{{.snapshot}}` and `--data-dir=/var/lib/etcd-restored` makes the DR procedure valid.
