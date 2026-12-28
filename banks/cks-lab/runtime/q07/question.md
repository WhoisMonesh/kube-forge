### Runtime Security Ticket: FAL-107 — Broken Falco Container Shell Alert Rule

SOC flagged that the custom Falco rule at `{{.rulePath}}` never fires and is tuned to a low severity. Fix the rule so it reliably alerts on interactive shells in containers.

- **Rule path:** `{{.rulePath}}`

**Acceptance criteria:**
- Rename rule to `rule: Detect Shell`.
- Replace `never_match` in `condition` with `spawned_process`.
- Raise severity to `priority: WARNING`.
- Retain full Falco rule structure (`desc`, `condition`, `output`, `tags`).
