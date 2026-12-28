```bash
cat <<'EOF' > /opt/course/kf-seccomp-{{.tag}}.json
{
  "defaultAction": "SCMP_ACT_ERRNO",
  "architectures": ["SCMP_ARCH_ARM64", "SCMP_ARCH_X86_64"],
  "syscalls": [{ "names": ["exit", "exit_group", "read", "write"], "action": "SCMP_ACT_ALLOW" }]
}
EOF
```
