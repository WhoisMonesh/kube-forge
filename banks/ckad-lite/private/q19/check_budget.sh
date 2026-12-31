#!/usr/bin/env bash
set -euo pipefail
probe() { kubectl get deployment/{{.deploy}} -n {{.namespace}} -o jsonpath="{.spec.template.spec.containers[0].startupProbe.$1}"; }
period=$(probe periodSeconds)
failures=$(probe failureThreshold)
delay=$(probe initialDelaySeconds)
if [ -z "$period" ] || [ -z "$failures" ]; then echo "no startupProbe found"; exit 1; fi
budget=$(( ${delay:-0} + period * failures ))
echo "startup budget is ${budget}s"
[ "$budget" -ge 60 ]
