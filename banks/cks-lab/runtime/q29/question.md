### Security Finding: SEC-129 — Seccomp Profile Fails Open by Default

The custom localhost seccomp profile at `/opt/course/kf-seccomp-{{.tag}}.json` uses `SCMP_ACT_ALLOW` as its `defaultAction`, making the syscall allowlist ineffective.

- **Profile path:** `/opt/course/kf-seccomp-{{.tag}}.json`

**Acceptance criteria:**
- Change `defaultAction` to `SCMP_ACT_ERRNO` (deny by default).
- Keep the `syscalls` allow rule set to `SCMP_ACT_ALLOW` and valid JSON structure.
