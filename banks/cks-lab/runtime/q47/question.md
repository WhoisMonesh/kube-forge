### Supply Chain Ticket: SUP-147 — Record Installed Trivy Scanner Version

Before quarterly compliance sign-off, record the installed Trivy CLI version output in `/opt/course/kf-trivy-{{.tag}}.txt`.

- **Output file:** `/opt/course/kf-trivy-{{.tag}}.txt`

**Acceptance criteria:**
- Overwrite `/opt/course/kf-trivy-{{.tag}}.txt` with `trivy --version` output containing `Version:`.
- Remove the `STALE-TRIVY-REPORT` marker.
