**Where to look:** Check `Supply Chain Security` task **Author Trivy High/Critical Image Scan Policy**. Inspect staged file(s): `{{.outFile}}` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat {{.outFile}}`
---
**Fix strategy:** The Trivy script scanned only `LOW,MEDIUM` severities with `--exit-code 0`, allowing vulnerable images straight into production. Switching to `--severity HIGH,CRITICAL --exit-code 1` makes the CI pipeline fail closed.
