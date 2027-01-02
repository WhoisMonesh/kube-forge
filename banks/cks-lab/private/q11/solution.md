```bash
# 1. Inspect current provider order
cat {{.cfgPath}}

# 2. Place aescbc first so new Secrets are encrypted at rest
printf '%s\n' 'apiVersion: apiserver.config.k8s.io/v1' 'kind: EncryptionConfiguration' 'resources:' '  - resources:' '      - secrets' '    providers:' '      - aescbc:' '          keys:' '            - name: key1' '              secret: c2VjcmV0LWtleS0xMjM0NTY3ODkwMTIzNDU2Nzg5MDE=' '      - identity: {}' > {{.cfgPath}}

# 3. Verify aescbc precedes identity
grep -n "aescbc\|identity" {{.cfgPath}} || true
```

**Root cause & fix:** Because `identity: {}` was listed first, the API server wrote every Secret in plaintext. Placing `aescbc` first encrypts all new Secrets at rest while keeping `identity` as a fallback for reading older unencrypted entries.
