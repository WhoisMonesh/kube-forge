Check `spec.completions` on Job `{{.job}}`.
---
Delete and recreate the Job from the updated manifest the live cluster resource because `spec.completions` is immutable.
