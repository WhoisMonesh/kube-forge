# Triple-Hardened Payment Pod

In **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`) enforcing all 3: `runAsNonRoot: true` (`runAsUser: 1000`), `readOnlyRootFilesystem: true`, and `allowPrivilegeEscalation: false`.
