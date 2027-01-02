#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap13
cat <<'KF_EOF_CAP13' > /opt/course/capstone/cap13/storageclass.yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: {{.sc}}
provisioner: kubernetes.io/no-provisioner
reclaimPolicy: Delete
volumeBindingMode: Immediate
KF_EOF_CAP13
cat <<'KF_EOF_CAP13' > /opt/course/capstone/cap13/statefulset.yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: {{.namespace}}
  labels:
    app: postgres
spec:
  serviceName: wrong-headless
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      containers:
        - name: postgres
          image: nginx:1.27-alpine
          ports:
            - containerPort: 5432
              name: postgres
  volumeClaimTemplates:
    - metadata:
        name: pgdata
      spec:
        accessModes: ["ReadOnlyMany"]
        storageClassName: old-hdd
        resources:
          requests:
            storage: 10Gi
KF_EOF_CAP13
cat <<'KF_RUNBOOK_CAP13' > /opt/course/capstone/cap13/INCIDENT_RUNBOOK.md
# Alert: DatabaseStatefulSetPVCPending (SEV-1) | PagerDuty #PD-9471

- **Scenario ID:** `cap13`
- **Workspace:** `/opt/course/capstone/cap13`
- **Bridge Channel:** `#inc-cap13-war-room`

## Incident Timeline
1) Primary Postgres pod in {{.namespace}} stuck Pending with unbound volumeClaimTemplate.
2) StorageClass {{.sc}} uses reclaimPolicy=Delete and Immediate binding; StatefulSet requests ReadOnlyMany on deleted old-hdd.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap13` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP13
cat <<'KF_LOGS_CAP13' > /opt/course/capstone/cap13/diagnostics.log
=== kube-forge live incident capture (cap13) ===
Warning  FailedScheduling  postgres-0  pod has unbound immediate PersistentVolumeClaims (storageClassName "old-hdd" not found)
Warning  AccessModeErr     ReadOnlyMany incompatible with PostgreSQL primary read/write workload
Warning  RetentionRisk     StorageClass/{{.sc}} reclaimPolicy=Delete risks irreversible data loss
KF_LOGS_CAP13

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap13/storageclass.yaml || true
kubectl apply -f /opt/course/capstone/cap13/statefulset.yaml || true
