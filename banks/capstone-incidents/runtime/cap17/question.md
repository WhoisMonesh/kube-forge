# SEV-1 Alert: SEV-1 ResourceQuota, LimitRange & OOMKilled Payment Pod

Pods for `{{.app}}` in `{{.namespace}}` are constantly `OOMKilled` (16Mi limit) while new rollouts fail admission because `ResourceQuota` is exhausted.

## Staged Incident Files
- `/opt/course/capstone/cap17/deployment.yaml`
- `/opt/course/capstone/cap17/quota.yaml`

## Acceptance Criteria
- `deployment.yaml`: raise container memory limit to `256Mi`.
- `quota.yaml`: raise `pods` cap to `20` and `limits.memory` to `8Gi`.
