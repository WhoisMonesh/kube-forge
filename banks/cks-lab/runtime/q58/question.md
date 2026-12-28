# Audit Policy for RBAC Changes

Create **`/opt/course/kf-audrb-{{.tag}}.yaml`** (`audit.k8s.io/v1`, `Policy`) logging `level: Metadata` for `roles` and `rolebindings` in group `rbac.authorization.k8s.io`.
