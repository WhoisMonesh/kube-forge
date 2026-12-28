# Enforce runAsNonRoot on Deployment

In **`{{.namespace}}`**, create Deployment **`{{.dep}}`** (`busybox:1.37`, `sleep 3600`) enforcing `runAsNonRoot: true` and `runAsUser: 1000`.
