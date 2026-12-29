# Missing InitContainer Gate Name Standard

A platform compliance check flagged Pod **`{{.pod}}`** in namespace **`{{.namespace}}`** (manifest: **the live cluster resource**) because its boot-gate initContainer uses a deprecated name instead of the required standard name **`{{.initName}}`**.

## Acceptance Criteria
- Rename the initContainer inside Pod **`{{.pod}}`** to **`{{.initName}}`**.
- Keep the shared `emptyDir` volume mounted at `/work` and main container `app` intact.
