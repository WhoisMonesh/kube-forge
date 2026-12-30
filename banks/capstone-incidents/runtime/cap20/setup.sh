#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap20
cat <<'KF_EOF_CAP20' > /opt/course/capstone/cap20/fluent-bit.conf
[INPUT]
    Name tail
    Path /var/log/containers/*.log
    Parser invalid_parser
    Refresh_Interval 60

[OUTPUT]
    Name es
    Host blackhole.local
    Port 9999
    TLS Off
KF_EOF_CAP20
cat <<'KF_EOF_CAP20' > /opt/course/capstone/cap20/pipeline-meta.json
{
  "namespace": "{{.namespace}}",
  "target": "blackhole.local:9999",
  "tlsEnabled": false
}
KF_EOF_CAP20
cat <<'KF_RUNBOOK_CAP20' > /opt/course/capstone/cap20/INCIDENT_RUNBOOK.md
# Alert: LogPipelineIngestionDrop (SEV-1) | PagerDuty #PD-9508

- **Scenario ID:** `cap20`
- **Workspace:** `/opt/course/capstone/cap20`
- **Bridge Channel:** `#inc-cap20-war-room`

## Incident Timeline
1) Zero logs received from {{.namespace}} nodes since parser switched to invalid_parser.
2) Output target drifted to plaintext blackhole.local:9999 instead of {{.endpoint}} with TLS On.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap20` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP20
cat <<'KF_LOGS_CAP20' > /opt/course/capstone/cap20/diagnostics.log
=== kube-forge live incident capture (cap20) ===
[error] [input:tail] parser 'invalid_parser' not registered — dropping container log lines
[error] [output:es] failed to connect blackhole.local:9999 (TLS Off)
KF_LOGS_CAP20
