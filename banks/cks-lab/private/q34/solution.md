```bash
# 1. Inspect current sysctl settings
cat /opt/course/kf-sysctl-{{.tag}}.conf

# 2. Enable reverse-path filtering in place
sed -i.bak 's/rp_filter=0/rp_filter=1/' /opt/course/kf-sysctl-{{.tag}}.conf && rm -f /opt/course/kf-sysctl-{{.tag}}.conf.bak

# 3. Verify updated setting
grep -n "rp_filter" /opt/course/kf-sysctl-{{.tag}}.conf || true
```

**Root cause & fix:** Disabling `rp_filter` weakens protection against spoofed source IP packets. Setting `net.ipv4.conf.all.rp_filter=1` enforces strict kernel source-validation checks.
