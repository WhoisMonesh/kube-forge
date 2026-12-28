#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-fpkg-{{.tag}}.yaml
- rule: Package Manager Run in Container
  desc: Detect runtime package installation inside immutable containers
  condition: >
    spawned_process and container
    and proc.name in (disabled_pkg_mgr)
  output: "Package manager executed (user=%user.name proc=%proc.cmdline container=%container.name)"
  priority: DEBUG
  tags: [container, immutability]
EOF
