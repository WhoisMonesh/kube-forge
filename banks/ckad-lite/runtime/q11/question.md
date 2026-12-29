# Memory Limit Policy Violation

Pod **`{{.pod}}`** in namespace **`{{.namespace}}`** (manifest: **the live cluster resource**) failed the memory sizing policy because its container limit is still configured at an undersized **`32Mi`**.

## Acceptance Criteria
- Update `resources.limits.memory` for container `app` on Pod **`{{.pod}}`** to **`{{.memLim}}`**.
- Keep existing CPU/memory requests and container configuration intact.
