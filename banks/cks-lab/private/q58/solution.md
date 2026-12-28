```bash
# 1. Inspect current AuditPolicy
cat /opt/course/kf-audrb-{{.tag}}.yaml

# 2. Switch rule to audit RBAC rolebindings and clusterrolebindings
sed -i.bak   -e 's/level: None/level: RequestResponse/'   -e 's/legacy.example.io/rbac.authorization.k8s.io/'   -e 's/"events"/"roles", "rolebindings", "clusterrolebindings"/'   /opt/course/kf-audrb-{{.tag}}.yaml && rm -f /opt/course/kf-audrb-{{.tag}}.yaml.bak

# 3. Verify updated AuditPolicy
cat /opt/course/kf-audrb-{{.tag}}.yaml
```

**Root cause & fix:** RBAC privilege escalations went unlogged because the policy targeted an obsolete API group with `level: None`. Auditing `rbac.authorization.k8s.io` role and binding resources at `RequestResponse` provides a full forensic trail.
