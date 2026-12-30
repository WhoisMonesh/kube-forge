# Post-Deploy Regression: SEV-1 Prometheus Scrape Blindspot & Alertmanager Blackhole

No metrics or SEV-1 alerts fired during last night's outage because Prometheus scraped the wrong metrics path/port and Alertmanager routed critical alerts to `null`.

## Staged Incident Files
- `/opt/course/capstone/cap19/prometheus.yaml`
- `/opt/course/capstone/cap19/alertmanager.yaml`

- `/opt/course/capstone/cap19/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap19/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `prometheus.yaml`: set `metrics_path: /metrics` and `scrape_interval: 15s`.
- `alertmanager.yaml`: change receiver from `null-drop` to `{{.channel}}`.
