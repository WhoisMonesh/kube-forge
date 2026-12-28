package docsproxy_test

import (
	"testing"

	"kube-forge/internal/docsproxy"
)

func TestAllowAndDenyOverrides(t *testing.T) {
	rules := docsproxy.DefaultRules()
	cases := []struct {
		host string
		path string
		want bool
	}{
		{"kubernetes.io", "/docs/concepts/", true},
		{"v1-31.docs.kubernetes.io", "/docs/", true},
		{"discuss.kubernetes.io", "/t/question/123", false},
		{"kubernetes.io", "/blog/2026/news", false},
		{"gateway-api.sigs.k8s.io", "/reference/", true},
		{"stackoverflow.com", "/questions/1", false},
	}
	for _, tc := range cases {
		got := rules.AllowedURL(tc.host, tc.path)
		if got != tc.want {
			t.Errorf("AllowedURL(%q, %q) = %v, want %v", tc.host, tc.path, got, tc.want)
		}
	}
}
