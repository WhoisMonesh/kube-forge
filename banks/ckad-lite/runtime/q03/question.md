# Missing Credential Key in Application Secret

The API service in namespace **`{{.namespace}}`** failed startup validation because Secret **`{{.secret}}`** (staged at **`/opt/course/ckad-q03-{{.secret}}.yaml`**) is missing the required credential key **`{{.key}}`**.

## Acceptance Criteria
- Ensure Secret **`{{.secret}}`** in namespace **`{{.namespace}}`** is type **`Opaque`** and contains key **`{{.key}}`** with a non-empty value.
- Keep the existing `APP_ENV` entry and Secret metadata intact.
- Remove the deprecated placeholder key **`LEGACY_TOKEN`** from the live Secret and staged manifest.
