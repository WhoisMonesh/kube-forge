#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course /opt/backup
if [ ! -f "{{.snapshot}}" ]; then
  mkdir -p "$(dirname "{{.snapshot}}")"
  echo "kube-forge etcd snapshot fixture" > "{{.snapshot}}"
fi
