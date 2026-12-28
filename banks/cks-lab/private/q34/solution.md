```bash
cat <<'EOF' > /opt/course/kf-sysctl-{{.tag}}.conf
net.ipv4.conf.all.rp_filter=1
net.ipv4.tcp_syncookies=1
EOF
```
