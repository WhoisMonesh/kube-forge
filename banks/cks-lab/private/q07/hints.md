**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Author Custom Falco Shell Detection Rule**. Inspect staged file(s): `{{.rulePath}}` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat {{.rulePath}}`
---
**Fix strategy:** The Falco rule used a disabled `never_match` condition, generic name, and `DEBUG` severity, silently suppressing shell alerts. Restoring `rule: Detect Shell`, `spawned_process`, and `priority: WARNING` re-enables runtime detection.
