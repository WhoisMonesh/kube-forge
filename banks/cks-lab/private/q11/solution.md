```bash
# 1. Inspect current provider order
cat {{.cfgPath}}

# 2. Place aescbc first so new Secrets are encrypted at rest
python3 -c '
p="{{.cfgPath}}"
t=open(p).read()
old="      - identity: {}\n      - aescbc:\n          keys:\n            - name: key1\n              secret: c2VjcmV0LWtleS0xMjM0NTY3ODkwMTIzNDU2Nzg5MDE=\n"
new="      - aescbc:\n          keys:\n            - name: key1\n              secret: c2VjcmV0LWtleS0xMjM0NTY3ODkwMTIzNDU2Nzg5MDE=\n      - identity: {}\n"
assert old in t, "expected provider block not found"
open(p,"w").write(t.replace(old,new))
'

# 3. Verify aescbc precedes identity
grep -n "aescbc\|identity" {{.cfgPath}} || true
```

**Root cause & fix:** Because `identity: {}` was listed first, the API server wrote every Secret in plaintext. Placing `aescbc` first encrypts all new Secrets at rest while keeping `identity` as a fallback for reading older unencrypted entries.
