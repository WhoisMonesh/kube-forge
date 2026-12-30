**Where to look:** Check `System Hardening` task **Author sysctl Hardening Config**. Inspect staged file(s): `/opt/course/kf-sysctl-{{.tag}}.conf` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-sysctl-{{.tag}}.conf`
---
**Fix strategy:** Disabling `rp_filter` weakens protection against spoofed source IP packets. Setting `net.ipv4.conf.all.rp_filter=1` enforces strict kernel source-validation checks.
