# Author etcd Snapshot Restore Runbook

Write a restore script to **`{{.outFile}}`** that uses `etcdutl snapshot restore` on **`{{.snapshot}}`** with an explicit `--data-dir` flag.
