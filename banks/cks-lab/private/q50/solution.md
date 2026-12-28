```bash
cat <<'EOF' > /opt/course/kf-adm-{{.tag}}.yaml
apiVersion: apiserver.config.k8s.io/v1
kind: AdmissionConfiguration
plugins:
  - name: ImagePolicyWebhook
    configuration:
      imagePolicy:
        defaultAllow: false
EOF
```
