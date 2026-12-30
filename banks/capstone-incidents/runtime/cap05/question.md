# On-Call Handoff: SEV-1 kube-apiserver Static Pod & Cert Permission Outage

Control-plane node `{{.node}}` lost `kube-apiserver` after certificate rotation and etcd flag editing. API requests time out with connection refused.

## Staged Incident Files
- `/opt/course/capstone/cap05/kube-apiserver.yaml`
- `/opt/course/capstone/cap05/pki-audit.json`

## Acceptance Criteria
- `kube-apiserver.yaml`: fix `--etcd-servers` to port `{{.etcd_port}}`, set `--anonymous-auth=false`, and set `--authorization-mode=Node,RBAC`.
- `pki-audit.json`: record tightened private key mode `0600` and owner `root:root`.
