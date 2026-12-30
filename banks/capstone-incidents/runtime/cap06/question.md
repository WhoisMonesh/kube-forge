# SEV-1 Alert: SEV-1 Kubelet Systemd Unit & Config Drift on Worker Node

Worker node `{{.node}}` went `NotReady` after a node-image upgrade. Systemd unit drop-in and kubelet YAML configuration drifted out of compliance.

## Staged Incident Files
- `/opt/course/capstone/cap06/10-kubeadm.conf`
- `/opt/course/capstone/cap06/config.yaml`

- `/opt/course/capstone/cap06/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap06/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `10-kubeadm.conf`: set `Restart=always` and point `--config=` to `/var/lib/kubelet/config.yaml`.
- `config.yaml`: set `cgroupDriver: {{.cgroup}}`, `authentication.anonymous.enabled: false`, `authorization.mode: Webhook`, and `rotateCertificates: true`.
