### Change Ticket: OBS-259 — Rename Logging Sidecar Container to Standard

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs an application container alongside a log-tailing sidecar. Log ingestion rules target container name `log-shipper`, but the sidecar is currently named `legacy-tailer`.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required second container name:** `log-shipper`
- **Staged manifest:** `/opt/course/cka-q59-sidecar.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` runs `log-shipper` as `containers[1].name`.
- `legacy-tailer` is removed from `/opt/course/cka-q59-sidecar.yaml`.
