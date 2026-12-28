#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-fnet-{{.tag}}.yaml
- rule: Outbound Crypto Mining Port
  desc: Detect outbound container connections to mining pool port 3333
  condition: >
    outbound and container
    and fd.rport = 8080
  output: "Mining connection detected (container=%container.name dest=%fd.name)"
  priority: NOTICE
  tags: [network, crypto]
EOF
