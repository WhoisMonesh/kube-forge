#!/usr/bin/env bash
set -euo pipefail
kubectl -n {{.namespace}} exec pod/frontend -- wget -qO- -T 3 http://api:8080 >/dev/null
if kubectl -n {{.namespace}} exec pod/frontend -- wget -qO- -T 2 http://api:9090 >/dev/null 2>&1; then
  echo "FAIL: frontend should not reach admin port 9090" >&2
  exit 1
fi
if kubectl -n {{.namespace}} exec pod/db -- wget -qO- -T 2 http://api:8080 >/dev/null 2>&1; then
  echo "FAIL: db should not reach api:8080" >&2
  exit 1
fi
echo "OK: 3-tier isolation verified"
