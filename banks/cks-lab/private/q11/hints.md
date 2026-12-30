**Where to look:** Check `Supply Chain Security` task **Configure EncryptionConfiguration Manifest**. Inspect staged file(s): `{{.cfgPath}}` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat {{.cfgPath}}`
---
**Fix strategy:** Because `identity: {}` was listed first, the API server wrote every Secret in plaintext. Placing `aescbc` first encrypts all new Secrets at rest while keeping `identity` as a fallback for reading older unencrypted entries.
