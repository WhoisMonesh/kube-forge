#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} run web-client --image=busybox:1.37 --restart=Always --labels=role={{.role}} --dry-run=client -o yaml -- sleep 3600 | kubectl apply -f -
kubectl -n {{.namespace}} run api-target --image=nginx:1.27-alpine --restart=Always --labels=app=api --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} expose pod api-target --port=80 --name=api --dry-run=client -o yaml | kubectl apply -f -
