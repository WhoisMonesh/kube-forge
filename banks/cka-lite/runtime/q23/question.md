# Fix Pending Pod with Bad nodeSelector

In namespace **`{{.namespace}}`**, Pod **`{{.pod}}`** is stuck `Pending` due to `nodeSelector: { rack: nonexistent-99 }`. Recreate it without that bad selector so it schedules and runs.
