#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} run quarantined-app --image=nginx:1.27-alpine --restart=Always --labels=app=quarantined --dry-run=client -o yaml | kubectl apply -f -
