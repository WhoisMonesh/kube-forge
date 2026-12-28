# CKS Exam Hardening Checklist

## Pod Security Admission (PSA)
```bash
k label ns prod pod-security.kubernetes.io/enforce=restricted --overwrite
k label ns prod pod-security.kubernetes.io/warn=restricted pod-security.kubernetes.io/audit=restricted --overwrite
```

## Container Hardening Minimums
- `runAsNonRoot: true`, explicit `runAsUser`
- `allowPrivilegeEscalation: false`
- `readOnlyRootFilesystem: true`
- `capabilities: { drop: ["ALL"] }`
- `seccompProfile: { type: RuntimeDefault }`
- `automountServiceAccountToken: false`

## Audit & Supply Chain
- **Never** log `secrets` at `RequestResponse` — always use **`Metadata`** level!
- Pin production images with immutable **`@sha256:`** digests.
- Scan images: `trivy image --severity HIGH,CRITICAL --exit-code 1 <image>`
- Encryption at rest: `apiserver.config.k8s.io/v1` `EncryptionConfiguration` with `aescbc` + `identity: {}` fallback.
