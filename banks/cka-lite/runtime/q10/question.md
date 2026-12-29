### Change Ticket: SCH-108 — PriorityClass Value Too Low for Preemption

Critical workloads assigned to `PriorityClass/{{.pc}}` are failing to preempt lower-priority batch jobs during node pressure because the class priority value was staged far too low.

- **PriorityClass:** `{{.pc}}`
- **Required priority `value`:** `{{.value}}`

**Acceptance criteria:**
- `PriorityClass/{{.pc}}` exists with `value: {{.value}}`.
- `globalDefault` remains `false` so standard workloads are unaffected.
