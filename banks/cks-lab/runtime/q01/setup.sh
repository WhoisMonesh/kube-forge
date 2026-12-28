#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
# Seed an unlabelled namespace with a baseline-compliant target ready for PSA hardening
kubectl -n {{.namespace}} label ns {{.namespace}} pod-security.kubernetes.io/enforce- 2>/dev/null || true
