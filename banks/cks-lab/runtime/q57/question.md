# Falco Rule: Package Manager Execution

Create **`/opt/course/kf-fpkg-{{.tag}}.yaml`** alerting when `apt` or `apk` runs inside a container (`priority: ERROR`).
