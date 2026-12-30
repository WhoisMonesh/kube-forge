**Where to look:** Open the staged files for **SEV-1 Prometheus Scrape Blindspot & Alertmanager Blackhole**: `/opt/course/capstone/cap19/prometheus.yaml`, `/opt/course/capstone/cap19/alertmanager.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap19` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap19/*` to spot every drifted setting.
---
**Fix strategy:** Scraping `/broken-metrics` every 15 minutes blinded dashboards, and Alertmanager routed `critical` alerts to `null-drop`.
