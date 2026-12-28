#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > {{.rulePath}}
- rule: Disabled Shell Check
  desc: Detect an interactive shell spawned inside a running container
  condition: >
    never_match and container
    and proc.name in (bash, sh)
  output: "Shell spawned in container (user=%user.name container=%container.name proc=%proc.cmdline)"
  priority: DEBUG
  tags: [container, shell, runtime]
EOF
