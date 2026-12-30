#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap06
cat <<'KF_EOF_CAP06' > /opt/course/capstone/cap06/10-kubeadm.conf
[Unit]
Description=kubelet: The Kubernetes Node Agent
After=network-online.target

[Service]
Restart=no
ExecStart=/usr/bin/kubelet --config=/var/lib/kubelet/broken.yaml --container-runtime-endpoint=unix:///run/containerd/containerd.sock
KF_EOF_CAP06
cat <<'KF_EOF_CAP06' > /opt/course/capstone/cap06/config.yaml
apiVersion: kubelet.config.k8s.io/v1beta1
kind: KubeletConfiguration
cgroupDriver: cgroupfs
authentication:
  anonymous:
    enabled: true
authorization:
  mode: AlwaysAllow
rotateCertificates: false
KF_EOF_CAP06
cat <<'KF_RUNBOOK_CAP06' > /opt/course/capstone/cap06/INCIDENT_RUNBOOK.md
# Alert: WorkerNodeNotReady (SEV-1) | PagerDuty #PD-9434

- **Scenario ID:** `cap06`
- **Workspace:** `/opt/course/capstone/cap06`
- **Bridge Channel:** `#inc-cap06-war-room`

## Incident Timeline
1) 07:03:12Z Node {{.node}} rebooted after OS kernel patch.
2) 07:03:49Z systemd reported kubelet.service inactive (dead) with Restart=no.
3) 07:04:01Z /var/lib/kubelet/broken.yaml not found; config.yaml reverted to cgroupfs + AlwaysAllow.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap06` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP06
cat <<'KF_LOGS_CAP06' > /opt/course/capstone/cap06/diagnostics.log
=== kube-forge live incident capture (cap06) ===
systemd[1]: kubelet.service: Failed with result 'exit-code' (Restart=no, refusing restart).
kubelet: failed to load KubeletConfig file /var/lib/kubelet/broken.yaml: open: no such file or directory
CIS-4.2.1 FAIL: anonymous.enabled=true | CIS-4.2.2 FAIL: authorization.mode=AlwaysAllow | cgroupDriver=cgroupfs mismatch with containerd
KF_LOGS_CAP06
