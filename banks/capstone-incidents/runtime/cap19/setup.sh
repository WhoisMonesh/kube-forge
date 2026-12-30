#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap19
cat <<'KF_EOF_CAP19' > /opt/course/capstone/cap19/prometheus.yaml
scrape_configs:
  - job_name: api-metrics
    metrics_path: /broken-metrics
    static_configs:
      - targets:
          - api-svc:{{.port}}
    scrape_interval: 15m
KF_EOF_CAP19
cat <<'KF_EOF_CAP19' > /opt/course/capstone/cap19/alertmanager.yaml
route:
  receiver: null-drop
  group_wait: 30s
  routes:
    - match:
        severity: critical
      receiver: null-drop
KF_EOF_CAP19
cat <<'KF_RUNBOOK_CAP19' > /opt/course/capstone/cap19/INCIDENT_RUNBOOK.md
# Alert: ObservabilityPipelineBlind (SEV-1) | PagerDuty #PD-9501

- **Scenario ID:** `cap19`
- **Workspace:** `/opt/course/capstone/cap19`
- **Bridge Channel:** `#inc-cap19-war-room`

## Incident Timeline
1) Dashboards went blank after scrape config drifted to /broken-metrics at 15m intervals.
2) Critical SEV-1 Alertmanager route redirected pager notifications to null-drop.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap19` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP19
cat <<'KF_LOGS_CAP19' > /opt/course/capstone/cap19/diagnostics.log
=== kube-forge live incident capture (cap19) ===
scrape_err job=api-metrics target=api-svc:{{.port}}/broken-metrics status=404 (interval=15m)
alertmanager route match={severity=critical} receiver=null-drop (dropped 7 critical alerts)
KF_LOGS_CAP19
