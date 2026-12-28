# Audit Policy Excluding Healthchecks

Create **`/opt/course/kf-audh-{{.tag}}.yaml`** with an `audit.k8s.io/v1` `Policy` setting `level: None` for `nonResourceURLs` `/healthz*`.
