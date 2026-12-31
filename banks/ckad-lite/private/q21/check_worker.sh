#!/usr/bin/env bash
set -euo pipefail
got=$(kubectl get deployment/{{.svc}}-worker -n {{.namespace}} -o jsonpath='{.spec.template.metadata.labels.app}/{.spec.template.metadata.labels.component} ready={.status.readyReplicas}')
echo "$got"
[ "$got" = "{{.svc}}/worker ready=1" ]
