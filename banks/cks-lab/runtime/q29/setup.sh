#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-seccomp-{{.tag}}.json
{
  "defaultAction": "SCMP_ACT_ALLOW",
  "architectures": ["SCMP_ARCH_X86_64", "SCMP_ARCH_AARCH64"],
  "syscalls": [
    {
      "names": ["read", "write", "exit", "exit_group", "futex", "close", "fstat"],
      "action": "SCMP_ACT_ALLOW"
    }
  ]
}
EOF
