### Compliance Ticket: PSA-126 — Enforce Baseline with Restricted Auditing

`Namespace/{{.namespace}}` currently runs under `enforce: privileged` and `audit: baseline`. Tighten enforcement to `baseline` and auditing to `restricted`.

- **Namespace:** `{{.namespace}}`
- **Staged manifest:** `/opt/course/cks-q26-psa-bs.yaml`

**Acceptance criteria:**
- `pod-security.kubernetes.io/enforce=baseline` and `pod-security.kubernetes.io/audit=restricted`.
