#!/usr/bin/env bash
set -euo pipefail
kubectl -n {{.namespace}} exec pod/web-client -- wget -qO- -T 3 http://api:8080 >/dev/null
if kubectl -n {{.namespace}} exec pod/rogue-client -- wget -qO- -T 2 http://api:8080 >/dev/null 2>&1; then
  echo "FAIL: rogue-client must be blocked" >&2
  exit 1
fi
echo "OK: micro-segmentation verified"
