# StatefulSet DNS Resolution Issue

Database clients in namespace **`{{.namespace}}`** cannot resolve individual StatefulSet pod DNS records via Service **`{{.svc}}`** (manifest: **`/opt/course/ckad-q15-{{.svc}}.yaml`**) because the Service was created as a standard `ClusterIP` instead of a **headless** Service.

## Acceptance Criteria
- Recreate Service **`{{.svc}}`** in namespace **`{{.namespace}}`** with **`spec.clusterIP: None`**.
- Keep the existing `selector` (`app: db`) and port `5432` intact.
