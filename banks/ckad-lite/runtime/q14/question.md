# Pod SecurityContext Non-Root

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** with `securityContext.runAsUser: {{.uid}}` and `runAsNonRoot: true`.
