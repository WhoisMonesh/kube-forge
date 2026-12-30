**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Falco Rule: Package Manager in Container**. Inspect staged file(s): `/opt/course/kf-fpkg-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-fpkg-{{.tag}}.yaml`
---
**Fix strategy:** A placeholder process name and `DEBUG` severity blinded runtime drift alerting. Watching `apk`, `apt-get`, and `yum` at `ERROR` priority detects live package tampering inside immutable containers.
