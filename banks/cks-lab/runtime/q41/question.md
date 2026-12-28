# Move Password to Secret

In **`{{.namespace}}`**, store `DB_PASS=rotated123` in Secret **`{{.secret}}`** and mount it as env var `DB_PASS` in Pod **`{{.pod}}`** via `secretKeyRef`.
