#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create sa {{.sa}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create role {{.sa}}-role --verb=* --resource=secrets --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create rolebinding {{.sa}}-rb --role={{.sa}}-role --serviceaccount={{.namespace}}:{{.sa}} --dry-run=client -o yaml | kubectl apply -f -
