package main

import (
	"strings"
	"testing"
)

func TestMemClusterKubectlAndShell(t *testing.T) {
	c := newMemCluster()
	setup := `mkdir -p /opt/course
kubectl create namespace ci-alpha --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/rbac.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: bot
  namespace: ci-alpha
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: reader
  namespace: ci-alpha
rules:
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list", "delete"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: reader-binding
  namespace: ci-alpha
subjects:
  - kind: ServiceAccount
    name: bot
    namespace: ci-alpha
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: reader
EOF
kubectl apply -f /opt/course/rbac.yaml`
	if res := c.runScript(setup); res.code != 0 {
		t.Fatalf("setup failed: %+v", res)
	}
	if !c.checkRBAC("delete", "pods", "system:serviceaccount:ci-alpha:bot", "ci-alpha") {
		t.Fatalf("expected delete allowed before fix")
	}

	fix := `sed -i.bak 's/"get", "list", "delete"/"get", "list"/' /opt/course/rbac.yaml && rm -f /opt/course/rbac.yaml.bak
kubectl apply -f /opt/course/rbac.yaml`
	if res := c.runScript(fix); res.code != 0 {
		t.Fatalf("fix failed: %+v", res)
	}
	if !c.checkRBAC("list", "pods", "system:serviceaccount:ci-alpha:bot", "ci-alpha") {
		t.Fatalf("expected list allowed after fix")
	}
	if c.checkRBAC("delete", "pods", "system:serviceaccount:ci-alpha:bot", "ci-alpha") {
		t.Fatalf("expected delete denied after fix")
	}
	got := c.runScript(`kubectl get pods -A`)
	if !strings.Contains(got.stdout, "coredns-wasm") {
		t.Fatalf("expected coredns-wasm in get pods -A, got: %s", got.stdout)
	}
}
