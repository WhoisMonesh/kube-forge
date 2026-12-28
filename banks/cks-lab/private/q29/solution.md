```bash
# 1. Inspect current seccomp profile JSON
cat /opt/course/kf-seccomp-{{.tag}}.json

# 2. Switch defaultAction from fail-open ALLOW to fail-closed ERRNO
sed -i.bak 's/"defaultAction": "SCMP_ACT_ALLOW"/"defaultAction": "SCMP_ACT_ERRNO"/' /opt/course/kf-seccomp-{{.tag}}.json && rm -f /opt/course/kf-seccomp-{{.tag}}.json.bak

# 3. Validate JSON syntax and contents
python3 -m json.tool /opt/course/kf-seccomp-{{.tag}}.json
```

**Root cause & fix:** A `defaultAction` of `SCMP_ACT_ALLOW` permits every unlisted syscall, defeating allowlisting. Changing it to `SCMP_ACT_ERRNO` blocks unlisted syscalls while keeping explicitly allowed calls working.
