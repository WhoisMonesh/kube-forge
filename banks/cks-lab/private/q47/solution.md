```bash
# 1. Inspect stale report
cat /opt/course/kf-trivy-{{.tag}}.txt

# 2. Capture live Trivy CLI version output
trivy --version > /opt/course/kf-trivy-{{.tag}}.txt

# 3. Verify report contains Version header
cat /opt/course/kf-trivy-{{.tag}}.txt
```

**Root cause & fix:** `/opt/course/kf-trivy-{{.tag}}.txt` held a stale placeholder instead of scanner version evidence. Redirecting `trivy --version` captures current tooling provenance for compliance audits.
