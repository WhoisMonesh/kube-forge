#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap01
cat <<'KF_EOF_CAP01' > /opt/course/capstone/cap01/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
  labels:
    app: {{.app}}
    ticket: {{.ticket}}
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
        - name: web
          image: nginx:1.27-alpine
          command: ["/bin/broken_entry"]
          ports:
            - containerPort: {{.port}}
          securityContext:
            privileged: true
            runAsNonRoot: false
            allowPrivilegeEscalation: true
KF_EOF_CAP01
cat <<'KF_EOF_CAP01' > /opt/course/capstone/cap01/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.app}}-svc
  namespace: {{.namespace}}
spec:
  type: ClusterIP
  selector:
    app: wrong-selector
  ports:
    - name: http
      port: 80
      targetPort: {{.port}}
KF_EOF_CAP01
cat <<'KF_EOF_CAP01' > /opt/course/capstone/cap01/namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    pod-security.kubernetes.io/enforce: privileged
    env: prod
KF_EOF_CAP01
cat <<'KF_RUNBOOK_CAP01' > /opt/course/capstone/cap01/INCIDENT_RUNBOOK.md
# Alert: CheckoutHTTP503Critical (SEV-1) | PagerDuty #PD-9410

- **Scenario ID:** `cap01`
- **Workspace:** `/opt/course/capstone/cap01`
- **Bridge Channel:** `#inc-cap01-war-room`

## Incident Timeline
1) 02:14:03Z Canary hotfix rollout triggered on checkout deployment.
2) 02:14:21Z Pod events shifted to CrashLoopBackOff (exec /bin/broken_entry: no such file or directory).
3) 02:14:38Z Endpoints object dropped from 2 ready addresses to <none>.
4) 02:14:52Z Admission audit flagged privileged=true & runAsNonRoot=false violation against restricted PSA profile.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap01` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP01
cat <<'KF_LOGS_CAP01' > /opt/course/capstone/cap01/diagnostics.log
=== kube-forge live incident capture (cap01) ===
Warning  Failed        2m14s (x5)  kubelet  Error: failed to start container "web": exec: "/bin/broken_entry": stat /bin/broken_entry: no such file or directory
Warning  BackOff       1m08s (x9)  kubelet  Back-off restarting failed container web
Normal   Scheduled     2m19s       default-scheduler  Successfully assigned {{.namespace}}/{{.app}}-7d8c9b-xk2q1 to worker-02
Warning  PolicyAudit   54s         pod-security-admission  violate "restricted:latest": privileged=true, allowPrivilegeEscalation=true, runAsNonRoot=false
Endpoints {{.app}}-svc: <none> (selector app=wrong-selector matched 0 pods)
KF_LOGS_CAP01

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl apply -f /opt/course/capstone/cap01/namespace.yaml || true
kubectl apply -f /opt/course/capstone/cap01/service.yaml || true
kubectl apply -f /opt/course/capstone/cap01/deployment.yaml || true
