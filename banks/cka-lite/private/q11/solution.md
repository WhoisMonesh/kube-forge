```bash
cat <<'EOF' | kubectl apply -f -
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: {{.plural}}.{{.group}}
spec:
  group: {{.group}}
  scope: Namespaced
  names:
    plural: {{.plural}}
    singular: item
    kind: ForgeItem
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
EOF
```
