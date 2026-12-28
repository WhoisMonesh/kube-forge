```bash
cat <<'EOF' > {{.outFile}}
#!/usr/bin/env bash
etcdutl snapshot restore {{.snapshot}} --data-dir=/var/lib/etcd-restored
EOF
chmod +x {{.outFile}}
```
