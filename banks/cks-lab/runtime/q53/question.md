# Falco Rule: Shell Spawn

Create **`/opt/course/kf-fshell-{{.tag}}.yaml`** containing a Falco rule matching `container.id != host and proc.name in (bash, sh)` with `priority: WARNING`.
