# EncryptionConfiguration for Secrets

Create **`/opt/course/kf-enc-{{.tag}}.yaml`** (`apiserver.config.k8s.io/v1`, `EncryptionConfiguration`) encrypting **`secrets`** with **`aescbc`** first and `identity` fallback.
