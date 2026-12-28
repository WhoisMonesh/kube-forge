### Governance Ticket: FIN-233 — Lower Default Container Memory LimitRange

The default memory limit in `LimitRange/default-limits` inside namespace `{{.namespace}}` was mistakenly set to `2Gi`, causing single containers to reserve excessive headroom.

- **Namespace:** `{{.namespace}}`
- **LimitRange:** `default-limits`
- **Required default memory limit:** `{{.mem}}`
- **Staged manifest:** `/opt/course/cka-q33-limitrange.yaml`

**Acceptance criteria:**
- `LimitRange/default-limits` enforces `default.memory: {{.mem}}` for containers.
- Staged manifest has `memory: 2Gi` removed.
