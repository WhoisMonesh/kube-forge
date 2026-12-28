### Supply Chain Ticket: SUP-144 — Image Signature Verification Disabled

`/opt/course/kf-cosign-{{.tag}}.yaml` has signature verification turned off. Enable `cosign` verification.

- **Policy path:** `/opt/course/kf-cosign-{{.tag}}.yaml`

**Acceptance criteria:**
- Set `verifier: cosign` and `verifySignature: true`.
