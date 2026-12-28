### Runtime Security Ticket: FAL-153 — Mining Pool Falco Rule Watches Wrong Port

`/opt/course/kf-fnet-{{.tag}}.yaml` monitors port `8080` at `NOTICE` priority instead of mining pool port `3333` at `WARNING`.

- **Rule path:** `/opt/course/kf-fnet-{{.tag}}.yaml`

**Acceptance criteria:**
- Match `fd.rport = 3333` and set `priority: WARNING`.
