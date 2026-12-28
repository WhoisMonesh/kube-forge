# Create Secret & Inject Env

In namespace **`{{.namespace}}`**, create Opaque Secret **`{{.secret}}`** with key `TOKEN=s3cr3t` and inject it as env var `API_TOKEN` in Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`).
