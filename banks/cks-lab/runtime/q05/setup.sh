#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
# Existing target workload + secret so candidates can immediately verify least-privilege RBAC.
kubectl -n {{.namespace}} create configmap app-config --from-literal=MODE=prod --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create secret generic db-secret --from-literal=PASS=do-not-read --dry-run=client -o yaml | kubectl apply -f -
