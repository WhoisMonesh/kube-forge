# Gateway Traffic Routing Outage

Users report HTTP 404 responses when accessing service **`{{.service}}`** in namespace **`{{.namespace}}`** through the cluster edge Gateway **`forge-gw`** (in namespace `default`). The HTTPRoute **`{{.routeName}}`** exists and is staged at **the live cluster resource**, but traffic is not reaching the backend.

## Acceptance Criteria
- Repair HTTPRoute **`{{.routeName}}`** in namespace **`{{.namespace}}`** so it attaches to Gateway **`forge-gw`** (namespace `default`).
- Preserve the backend Service reference **`{{.service}}`** on port `80` and the full manifest structure.
- Ensure the invalid placeholder Gateway reference (`legacy-gw`) is removed.
