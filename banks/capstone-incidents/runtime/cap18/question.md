# SEV-2 Alert: SEV-1 HPA & Autoscaling Target Thrash Incident

Autoscaler for `{{.app}}` in `{{.namespace}}` cannot scale during peak traffic because `scaleTargetRef` points to a stale Deployment and `maxReplicas` is pinned to `1`.

## Staged Incident Files
- `/opt/course/capstone/cap18/hpa.yaml`

## Acceptance Criteria
- Point `scaleTargetRef.name` to `{{.app}}`.
- Set `minReplicas: 2`, `maxReplicas: {{.max}}`, and `averageUtilization: 70`.
