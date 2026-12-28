```bash
# 1. Inspect current signature verification policy
cat /opt/course/kf-cosign-{{.tag}}.yaml

# 2. Enable cosign signature verification in place
sed -i.bak   -e 's/verifier: unsigned/verifier: cosign/'   -e 's/verifySignature: false/verifySignature: true/'   /opt/course/kf-cosign-{{.tag}}.yaml && rm -f /opt/course/kf-cosign-{{.tag}}.yaml.bak

# 3. Verify updated policy
cat /opt/course/kf-cosign-{{.tag}}.yaml
```

**Root cause & fix:** Setting `verifier: unsigned` and `verifySignature: false` bypassed image provenance checks. Enabling `cosign` with `verifySignature: true` ensures only cryptographically signed images run.
