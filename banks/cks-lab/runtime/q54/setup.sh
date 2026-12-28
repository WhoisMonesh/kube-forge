#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-fshd-{{.tag}}.yaml
- rule: Read Sensitive Shadow File
  desc: Detect container reads of /etc/shadow
  condition: >
    open_read and container
    and fd.name = /etc/hostname
  output: "Sensitive file opened (user=%user.name file=%fd.name container=%container.name)"
  priority: INFO
  tags: [filesystem, credentials]
EOF
