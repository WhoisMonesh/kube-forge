# Compliance Audit Finding: SEV-1 Container Escape Exposure (hostPID, hostNetwork & Capabilities)

Runtime admission review rejected `{{.app}}` in `{{.namespace}}` for exposing host namespaces and writable root filesystem.

## Staged Incident Files
- `/opt/course/capstone/cap11/pod.yaml`

## Acceptance Criteria
- Disable `hostPID` and `hostNetwork`.
- Set `readOnlyRootFilesystem: true` and `allowPrivilegeEscalation: false`.
