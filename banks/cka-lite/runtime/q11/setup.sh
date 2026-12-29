#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: {{.plural}}.{{.group}}
  labels:
    app.kubernetes.io/part-of: platform-apis
spec:
  group: {{.group}}
  scope: Cluster
  names:
    plural: {{.plural}}
    singular: item
    kind: ForgeItem
    shortNames:
      - fi
  versions:
    - name: v1alpha1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                target:
                  type: string
                retentionDays:
                  type: integer
EOF
