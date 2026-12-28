#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
# Realistic frontend/backend pair so default-deny NetworkPolicy has live targets.
kubectl -n {{.namespace}} run api-backend --image=nginx:1.27-alpine --restart=Always --labels=app=api --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} expose pod api-backend --port=80 --name=api-svc --dry-run=client -o yaml | kubectl apply -f -
