# Default-Deny Ingress NetworkPolicy

In namespace **`{{.namespace}}`**, create a `NetworkPolicy` named **`{{.policy}}`** that selects **all Pods** (`podSelector: {}`) and blocks all incoming traffic (`policyTypes: ["Ingress"]` with no ingress rules).
