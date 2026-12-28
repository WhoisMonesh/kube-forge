# Restrict Egress to Internal CIDR

In namespace **`{{.namespace}}`**, create NetworkPolicy **`egress-internal-only`** allowing outbound `Egress` only to `ipBlock.cidr: 10.0.0.0/8` (blocking public internet).
