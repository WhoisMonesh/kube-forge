# Contributing to kube-forge

Thanks for contributing to **kube-forge**! Contributions of original exam tasks, grader assertions, UI improvements, and bug fixes are welcome.

## Principles

1. **Zero external Go dependencies:** Keep `go.mod` dependency-free (Go stdlib only).
2. **True answer-key separation:** Put candidate-safe instructions and `setup.sh` inside `banks/<id>/runtime/<qid>/`. Put solutions, hints, and `checks.json` inside `banks/<id>/private/<qid>/`.
3. **100% original content:** Do not copy questions from copyrighted exams or third-party simulators.
4. **Keep RAM lean:** Target comfortable execution on 8 GB laptops.

## Adding or Editing Questions

1. Create `banks/<bank-id>/runtime/<qid>/question.md` (and optional `setup.sh`).
2. Create `banks/<bank-id>/private/<qid>/solution.md`, `hints.md`, and `checks.json`.
3. Register the question in `banks/<bank-id>/exam.json` including `docs[]` links (for hands-on banks). Ensure `domainWeights` sums to `100`.
4. Run validation and tests:

```bash
./kf validate
go vet ./...
go test -race ./...
cd web && npx tsc --noEmit && npm run build
```

## Available Declarative Check Kinds (`checks.json`)

| Kind | Purpose |
|---|---|
| `k8s_exists` | Checks that a resource exists |
| `k8s_jsonpath` | Matches a JSONPath value (`equals` or `contains`) |
| `k8s_replicas_ready` | Verifies Deployment ready replicas match desired |
| `k8s_rbac` | Runs `kubectl auth can-i` for a ServiceAccount/User |
| `k8s_psa_enforced` | Checks namespace `pod-security.kubernetes.io/enforce` label |
| `k8s_gateway_route` | Verifies `HTTPRoute` attaches to expected `Gateway` |
| `k8s_netpol_exists` | Checks `NetworkPolicy` exists and enforces `policyTypes` |
| `k8s_container_security` | Checks `runAsNonRoot`, `readOnlyRootFilesystem`, or `allowPrivilegeEscalation: false` |
| `k8s_service_endpoints` | Verifies Service has ready endpoint addresses |
| `file_contains` | Checks file contents on shared `/opt/course` or `/opt/backup` |
| `http_status` | Verifies HTTP endpoint returns expected status code |
| `script` | Runs private validation script without copying it to candidate disk |
