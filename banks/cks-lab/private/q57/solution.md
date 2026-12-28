```bash
# 1. Inspect current Falco rule
cat /opt/course/kf-fpkg-{{.tag}}.yaml

# 2. Match real package managers and set priority ERROR
sed -i.bak   -e 's/disabled_pkg_mgr/apk, apt-get, yum/'   -e 's/priority: DEBUG/priority: ERROR/'   /opt/course/kf-fpkg-{{.tag}}.yaml && rm -f /opt/course/kf-fpkg-{{.tag}}.yaml.bak

# 3. Verify updated rule
cat /opt/course/kf-fpkg-{{.tag}}.yaml
```

**Root cause & fix:** A placeholder process name and `DEBUG` severity blinded runtime drift alerting. Watching `apk`, `apt-get`, and `yum` at `ERROR` priority detects live package tampering inside immutable containers.
