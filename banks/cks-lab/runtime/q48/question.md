### Supply Chain Ticket: SUP-148 — Dockerfile Standard Specifies Root User

The Dockerfile hardening guide at `/opt/course/kf-df-{{.tag}}.md` mistakenly instructs teams to run containers as `USER root`.

- **Guide path:** `/opt/course/kf-df-{{.tag}}.md`

**Acceptance criteria:**
- Update the guideline to require `USER 1000` and remove `USER root`.
