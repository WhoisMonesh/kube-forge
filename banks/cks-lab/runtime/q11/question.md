### Security Finding: KMS-111 — Secrets Written Unencrypted to etcd

A control-plane review found that `{{.cfgPath}}` places the plaintext provider ahead of encryption, so newly created Secrets are still stored unencrypted in etcd.

- **Config path:** `{{.cfgPath}}`

**Acceptance criteria:**
- Move `aescbc` ahead of `identity: {}` so Kubernetes encrypts new Secrets while still reading legacy plaintext records.
- Preserve the full `EncryptionConfiguration` YAML structure and key entry.
