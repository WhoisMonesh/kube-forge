### Runtime Security Ticket: FAL-157 — Package Manager Drift Rule Disabled

`/opt/course/kf-fpkg-{{.tag}}.yaml` matches a dummy binary name (`disabled_pkg_mgr`) at `DEBUG` priority instead of real package managers (`apk, apt-get, yum`) at `ERROR`.

- **Rule path:** `/opt/course/kf-fpkg-{{.tag}}.yaml`

**Acceptance criteria:**
- Match `apk` (alongside `apt-get`, `yum`) and escalate to `priority: ERROR`.
