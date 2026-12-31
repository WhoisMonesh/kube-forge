**Where to look:** Check `Application Design and Build` task **Partitioned Import Job Repeats One Slice**. Target namespace: `{{.namespace}}`. Compare what each Pod of `job/{{.job}}` printed, not only the Job status.
---
**How to inspect:** Run `kubectl get pods -n {{.namespace}}` and `kubectl logs` on two different Pods of the Job, then `kubectl get job {{.job}} -n {{.namespace}} -o yaml`. Look at which variable the command reads and which Job setting creates that variable.
---
**Fix strategy:** `JOB_COMPLETION_INDEX` exists only when the Job uses `completionMode: Indexed`. That field is immutable, so delete the Job and create it again from the corrected manifest.
