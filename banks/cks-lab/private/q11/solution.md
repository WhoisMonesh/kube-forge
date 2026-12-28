```bash
cat <<'EOF' > {{.cfgPath}}
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources: [secrets]
    providers:
      - aescbc:
          keys: [{ name: k1, secret: c2VjcmV0LWtleS0zMi1ieXRlcy1sb25nLTEyMzQ1Njc= }]
      - identity: {}
EOF
```
