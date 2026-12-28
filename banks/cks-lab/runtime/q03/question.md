# Deploy Non-Root Seccomp-Profiled Pod

In namespace **`{{.namespace}}`**, deploy Pod **`{{.pod}}`** with `runAsNonRoot: true`, `runAsUser: {{.uid}}`, and `seccompProfile.type: RuntimeDefault`.
