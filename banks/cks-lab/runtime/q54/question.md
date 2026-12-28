### Runtime Security Ticket: FAL-154 — Credential Access Rule Targets Wrong File

The Falco rule at `/opt/course/kf-fshd-{{.tag}}.yaml` monitors `/etc/hostname` at `INFO` priority instead of `/etc/shadow` at `CRITICAL`.

- **Rule path:** `/opt/course/kf-fshd-{{.tag}}.yaml`

**Acceptance criteria:**
- Match `/etc/shadow` and set `priority: CRITICAL`.
