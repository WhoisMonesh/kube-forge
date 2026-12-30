```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap19 && head -n 60 /opt/course/capstone/cap19/prometheus.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|metrics_path: /broken-metrics|metrics_path: /metrics|g' /opt/course/capstone/cap19/prometheus.yaml && rm -f /opt/course/capstone/cap19/prometheus.yaml.bak
sed -i.bak 's|scrape_interval: 15m|scrape_interval: 15s|g' /opt/course/capstone/cap19/prometheus.yaml && rm -f /opt/course/capstone/cap19/prometheus.yaml.bak
sed -i.bak 's|receiver: null-drop|receiver: {{.channel}}|g' /opt/course/capstone/cap19/alertmanager.yaml && rm -f /opt/course/capstone/cap19/alertmanager.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap19/*
```

**Root cause & fix:** Scraping `/broken-metrics` every 15 minutes blinded dashboards, and Alertmanager routed `critical` alerts to `null-drop`.
