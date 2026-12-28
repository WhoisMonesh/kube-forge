```bash
# 1. Inspect the stale report file
head -n 5 {{.outFile}}

# 2. Regenerate the pod restart summary from the live cluster
kubectl get pods -A -o wide > {{.outFile}}

# 3. Verify the report header and content
head -n 10 {{.outFile}}
```

**Root cause & fix:** `{{.outFile}}` contained only a stale placeholder comment instead of live cluster telemetry. Redirecting `kubectl get pods -A -o wide` replaces it with current pod status and restart counts across all namespaces.
