# NetworkPolicy Allowing Specific Pod Label

In namespace **`{{.namespace}}`**, create NetworkPolicy **`{{.policy}}`** allowing Ingress from Pods matching label `role={{.role}}`.
