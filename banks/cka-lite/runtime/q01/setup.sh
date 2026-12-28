#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
# Realistic CI workload pod so candidates can immediately inspect & verify RBAC access.
kubectl -n {{.namespace}} run ci-runner --image=busybox:1.37 --restart=Always --labels=app=ci-runner --dry-run=client -o yaml -- sleep 3600 | kubectl apply -f -
