**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Falco Rule: Outbound Connection to Mining Port**. Inspect staged file(s): `/opt/course/kf-fnet-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-fnet-{{.tag}}.yaml`
---
**Fix strategy:** Watching port `8080` at `NOTICE` severity flooded alerts with HTTP traffic while missing mining pools on `3333`. Updating to `fd.rport = 3333` and `WARNING` restores high-signal detection.
