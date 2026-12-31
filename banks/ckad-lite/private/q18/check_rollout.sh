#!/usr/bin/env bash
set -euo pipefail
v=$(kubectl get deployment/{{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].env[0].value}')
if [ "$v" != "v2" ]; then echo "APP_VERSION is '$v', want v2"; exit 1; fi
c=$(kubectl get deployment/{{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.volumes[0].persistentVolumeClaim.claimName}:{.spec.template.spec.containers[0].volumeMounts[0].mountPath}')
if [ "$c" != "{{.deploy}}-data:/data" ]; then echo "volume is '$c', want {{.deploy}}-data:/data"; exit 1; fi
kubectl rollout status deployment/{{.deploy}} -n {{.namespace}} --timeout=10s
