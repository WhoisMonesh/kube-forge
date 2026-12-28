```bash
cat <<'EOF' > /opt/course/kf-enc-{{.tag}}.yaml
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources:
      - secrets
    providers:
      - aescbc:
          keys:
            - name: key1
              secret: c2VjcmV0LWtleS1mb3Ita3ViZS1mb3JnZS0zMmJ5dGU=
      - identity: {}
EOF
```
