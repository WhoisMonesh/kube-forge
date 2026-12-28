### Supply Chain Ticket: SUP-110 — CI Trivy Gate Fails to Block Critical CVEs

Our CI scanner script at `{{.outFile}}` runs successfully even when images contain `HIGH` or `CRITICAL` vulnerabilities.

- **Script path:** `{{.outFile}}`

**Acceptance criteria:**
- Scan `HIGH,CRITICAL` severities with `trivy image`.
- Fail the build using `--exit-code 1` (remove `--exit-code 0`).
- Preserve the bash header and `IMAGE` parameter handling.
