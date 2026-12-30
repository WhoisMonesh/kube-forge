```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap20 && head -n 60 /opt/course/capstone/cap20/fluent-bit.conf

# 2. Apply surgical in-place fixes
sed -i.bak 's|Parser invalid_parser|Parser cri|g' /opt/course/capstone/cap20/fluent-bit.conf && rm -f /opt/course/capstone/cap20/fluent-bit.conf.bak
sed -i.bak 's|Refresh_Interval 60|Refresh_Interval 5|g' /opt/course/capstone/cap20/fluent-bit.conf && rm -f /opt/course/capstone/cap20/fluent-bit.conf.bak
sed -i.bak 's|Host blackhole.local|Host logs-ingest|g' /opt/course/capstone/cap20/fluent-bit.conf && rm -f /opt/course/capstone/cap20/fluent-bit.conf.bak
sed -i.bak 's|Port 9999|Port 9200|g' /opt/course/capstone/cap20/fluent-bit.conf && rm -f /opt/course/capstone/cap20/fluent-bit.conf.bak
sed -i.bak 's|TLS Off|TLS On|g' /opt/course/capstone/cap20/fluent-bit.conf && rm -f /opt/course/capstone/cap20/fluent-bit.conf.bak
sed -i.bak 's|"blackhole.local:9999"|"{{.endpoint}}"|g' /opt/course/capstone/cap20/pipeline-meta.json && rm -f /opt/course/capstone/cap20/pipeline-meta.json.bak
sed -i.bak 's|"tlsEnabled": false|"tlsEnabled": true|g' /opt/course/capstone/cap20/pipeline-meta.json && rm -f /opt/course/capstone/cap20/pipeline-meta.json.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap20/*
```

**Root cause & fix:** Fluent Bit failed parsing container logs with `invalid_parser` and shipped logs plaintext to `blackhole.local:9999`.
