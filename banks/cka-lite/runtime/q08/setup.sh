#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create deployment {{.deploy}} --image=nginx:1.27-alpine --replicas=1 --dry-run=client -o yaml   | kubectl set resources --local -f - --requests=cpu=100m,memory=64Mi -o yaml   | kubectl apply -f -
