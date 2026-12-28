### CIS Benchmark Ticket: CIS-130 — Worker Node SSH Baseline Permits Root Login

The host hardening baseline document at `/opt/course/kf-harden-{{.tag}}.md` still permits direct SSH root login.

- **Document path:** `/opt/course/kf-harden-{{.tag}}.md`

**Acceptance criteria:**
- Update the SSH baseline to set `PermitRootLogin no` and remove `PermitRootLogin yes`.
- Keep all remaining CIS hardening items intact.
