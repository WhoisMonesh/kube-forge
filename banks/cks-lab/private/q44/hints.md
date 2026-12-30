**Where to look:** Check `Supply Chain Security` task **Author Cosign Image Signature Policy**. Inspect staged file(s): `/opt/course/kf-cosign-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-cosign-{{.tag}}.yaml`
---
**Fix strategy:** Setting `verifier: unsigned` and `verifySignature: false` bypassed image provenance checks. Enabling `cosign` with `verifySignature: true` ensures only cryptographically signed images run.
