#!/usr/bin/env bash
set -euo pipefail
kubectl exec -n {{.namespace}} pod/client -- sh -c 'i=0; while [ $i -lt 20 ]; do wget -qO- -T 2 http://{{.svc}} >/dev/null || exit 1; i=$((i+1)); done'
