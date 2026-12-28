#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} run {{.pod}} --image=nginx:does-not-exist-999 --dry-run=client -o yaml | kubectl apply -f -
