# Log Shipper Blocking Main Application Startup

In namespace **`{{.namespace}}`**, Pod **`{{.pod}}`** (manifest: **`/opt/course/ckad-q09-{{.pod}}.yaml`**) hangs during initialization because the `log-shipper` initContainer is running forever instead of starting as a **native Kubernetes sidecar container**.

## Acceptance Criteria
- Convert `log-shipper` inside `spec.initContainers` of Pod **`{{.pod}}`** to a native sidecar container (`restartPolicy: Always`).
- Keep the shared `/var/log/app` `emptyDir` volume and main container `app` intact.
