**Where to look:** Check `Troubleshooting` task **Troubleshooting: Export Pod Restart Summary**. Inspect staged file(s): `{{.outFile}}` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`head -n 5 {{.outFile}}`
---
**Fix strategy:** `{{.outFile}}` contained only a stale placeholder comment instead of live cluster telemetry. Redirecting `kubectl get pods -A -o wide` replaces it with current pod status and restart counts across all namespaces.
