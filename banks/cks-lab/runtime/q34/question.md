### CIS Benchmark Ticket: CIS-134 — Reverse-Path Filtering Disabled in sysctl Config

The node kernel hardening profile at `/opt/course/kf-sysctl-{{.tag}}.conf` disables IP spoofing protection (`rp_filter=0`).

- **Config path:** `/opt/course/kf-sysctl-{{.tag}}.conf`

**Acceptance criteria:**
- Enable strict reverse-path filtering (`net.ipv4.conf.all.rp_filter=1`) and keep the rest of the baseline intact.
