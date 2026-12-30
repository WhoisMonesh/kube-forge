#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap20
cat <<'KF_EOF_CAP20' > /opt/course/capstone/cap20/fluent-bit.conf
[INPUT]
    Name tail
    Path /var/log/containers/*.log
    Parser invalid_parser
    Refresh_Interval 60

[OUTPUT]
    Name es
    Host blackhole.local
    Port 9999
    TLS Off
KF_EOF_CAP20
cat <<'KF_EOF_CAP20' > /opt/course/capstone/cap20/pipeline-meta.json
{
  "namespace": "{{.namespace}}",
  "target": "blackhole.local:9999",
  "tlsEnabled": false
}
KF_EOF_CAP20
