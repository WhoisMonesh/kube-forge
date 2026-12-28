#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create sa {{.sa}} --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create role {{.sa}}-exec --verb=create --resource=pods/exec --dry-run=client -o yaml | kubectl apply -f -
kubectl -n {{.namespace}} create rolebinding {{.sa}}-exec-rb --role={{.sa}}-exec --serviceaccount={{.namespace}}:{{.sa}} --dry-run=client -o yaml | kubectl apply -f -
