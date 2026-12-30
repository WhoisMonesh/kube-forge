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
