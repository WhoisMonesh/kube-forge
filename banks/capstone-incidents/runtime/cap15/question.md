# Change Request: SEV-1 Helm Release Values & Kustomize Overlay Drift

GitOps drift alert fired for `{{.env}}`: Helm values disabled TLS and set wrong replica count, while the Kustomize overlay points at `staging` namespace.

## Staged Incident Files
- `/opt/course/capstone/cap15/values-prod.yaml`
- `/opt/course/capstone/cap15/kustomization.yaml`

- `/opt/course/capstone/cap15/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap15/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `values-prod.yaml`: set `replicaCount: {{.replicas}}`, `ingress.tls.enabled: true`, and `memory: 512Mi`.
- `kustomization.yaml`: set `namespace: {{.env}}`.
