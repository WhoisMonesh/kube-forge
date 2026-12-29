#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: backupschedules.{{.group}}
spec:
  group: {{.group}}
  scope: Cluster
  names:
    plural: backupschedules
    singular: backupschedule
    kind: BackupSchedule
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                cron:
                  type: string
                retention:
                  type: integer
EOF
