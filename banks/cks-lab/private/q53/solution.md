```bash
# 1. Inspect current Falco rule
cat /opt/course/kf-fnet-{{.tag}}.yaml

# 2. Target mining port 3333 and raise priority to WARNING
sed -i.bak   -e 's/fd.rport = 8080/fd.rport = 3333/'   -e 's/priority: NOTICE/priority: WARNING/'   /opt/course/kf-fnet-{{.tag}}.yaml && rm -f /opt/course/kf-fnet-{{.tag}}.yaml.bak

# 3. Verify updated rule
cat /opt/course/kf-fnet-{{.tag}}.yaml
```

**Root cause & fix:** Watching port `8080` at `NOTICE` severity flooded alerts with HTTP traffic while missing mining pools on `3333`. Updating to `fd.rport = 3333` and `WARNING` restores high-signal detection.
