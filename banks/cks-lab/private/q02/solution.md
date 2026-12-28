```bash
# 1. Inspect current AuditPolicy rules
cat {{.auditPath}}

# 2. Downgrade Secrets rule logging level from RequestResponse to Metadata
sed -i.bak 's/level: RequestResponse/level: Metadata/' {{.auditPath}} && rm -f {{.auditPath}}.bak

# 3. Verify updated AuditPolicy
grep -n "level:\|secrets" {{.auditPath}} || true
```

**Root cause & fix:** Logging `secrets` at `RequestResponse` exposes plaintext base64-encoded credentials inside audit log pipelines. Changing that rule to `level: Metadata` retains who/what/when accountability without persisting secret payloads.
