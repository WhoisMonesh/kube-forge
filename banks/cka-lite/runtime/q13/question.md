### Scheduling Ticket: SCH-214 — Pod Cannot Schedule on Tainted Dedicated Pool

Worker pod `{{.pod}}` in namespace `{{.namespace}}` needs to tolerate nodes tainted with `{{.taintKey}}={{.taintVal}}:NoSchedule`, but its toleration block was copied from an old cluster pool and does not match.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required toleration:** key `{{.taintKey}}`, operator `Equal`, value `{{.taintVal}}`, effect `NoSchedule`
- **Staged manifest:** `/opt/course/cka-q13-toleration.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` tolerates `{{.taintKey}}={{.taintVal}}:NoSchedule`.
- Old `wrong-key` / `PreferNoSchedule` drift is removed from the manifest.
