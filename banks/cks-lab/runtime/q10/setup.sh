#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/cks-trivy
cat <<'EOF' > /opt/course/cks-trivy/trivy-report.json
{
  "ArtifactName": "legacy-web:1.14",
  "Results": [
    {
      "Target": "legacy-web:1.14 (alpine 3.10)",
      "Vulnerabilities": [
        {"VulnerabilityID": "CVE-2023-44487", "Severity": "HIGH", "PkgName": "nghttp2"},
        {"VulnerabilityID": "CVE-2021-44228", "Severity": "CRITICAL", "PkgName": "log4j-core"}
      ]
    }
  ]
}
EOF
