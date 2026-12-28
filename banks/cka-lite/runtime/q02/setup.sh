#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create deployment {{.service}} --image=nginx:1.27-alpine --replicas=1 --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} expose deployment {{.service}} --port={{.port}} --target-port=80 --dry-run=client -o yaml | kubectl apply -f -
