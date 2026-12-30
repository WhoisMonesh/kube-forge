# Staging Promotion Blocker: SEV-1 Image Supply-Chain Policy & Seccomp Profile Drift

Release gate blocked `{{.app}}` in `{{.namespace}}` due to mutable `:latest` image tag, missing `RuntimeDefault` seccomp profile, and disabled signature verification.

## Staged Incident Files
- `/opt/course/capstone/cap12/deploy.yaml`
- `/opt/course/capstone/cap12/verify-policy.json`

- `/opt/course/capstone/cap12/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap12/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `deploy.yaml`: set seccompProfile `type: RuntimeDefault` and pin image tag to `:v1.4.2`.
- `verify-policy.json`: enable both `verifySignatures` and `blockCriticalCVEs`.
