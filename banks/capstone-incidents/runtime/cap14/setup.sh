#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap14
cat <<'KF_EOF_CAP14' > /opt/course/capstone/cap14/deploy.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
  labels:
    app: {{.app}}
spec:
  replicas: 2
  selector:
    matchLabels:
      app: {{.app}}
  template:
    metadata:
      labels:
        app: {{.app}}
    spec:
      containers:
        - name: nginx
          image: nginx:1.27-alpine
          ports:
            - containerPort: 80
          readinessProbe:
            httpGet:
              path: /bad-health
              port: 80
          volumeMounts:
            - name: cfg
              mountPath: /etc/nginx/conf.d/app.conf
              subPath: wrong.conf
      volumes:
        - name: cfg
          configMap:
            name: {{.app}}-cm
KF_EOF_CAP14
cat <<'KF_EOF_CAP14' > /opt/course/capstone/cap14/configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.app}}-cm
  namespace: {{.namespace}}
data:
  app.conf: "server { listen 80; }"
KF_EOF_CAP14
cat <<'KF_RUNBOOK_CAP14' > /opt/course/capstone/cap14/INCIDENT_RUNBOOK.md
# Alert: ConfigMapSubPathProbeFail (SEV-1) | PagerDuty #PD-9477

- **Scenario ID:** `cap14`
- **Workspace:** `/opt/course/capstone/cap14`
- **Bridge Channel:** `#inc-cap14-war-room`

## Incident Timeline
1) {{.app}} in {{.namespace}} fails readiness probe against /bad-health.
2) Mounted ConfigMap key wrong.conf does not exist (ConfigMap defines app.conf).

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap14` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP14
cat <<'KF_LOGS_CAP14' > /opt/course/capstone/cap14/diagnostics.log
=== kube-forge live incident capture (cap14) ===
Warning  Unhealthy  kubelet  Readiness probe failed: HTTP probe failed with statuscode: 404 (/bad-health)
Warning  FailedMount  subPath "wrong.conf" not found in ConfigMap/{{.app}}-cm (available: app.conf)
KF_LOGS_CAP14

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap14/configmap.yaml || true
kubectl apply -f /opt/course/capstone/cap14/deploy.yaml || true
