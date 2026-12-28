package docsproxy_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestProxyAuditStats(t *testing.T) {
	h := docsproxy.NewHandler(docsproxy.DefaultRules())

	// Blocked absolute HTTP request
	req1 := httptest.NewRequest(http.MethodGet, "http://discuss.kubernetes.io/t/1", nil)
	req1.Host = "discuss.kubernetes.io"
	rw1 := httptest.NewRecorder()
	h.ServeHTTP(rw1, req1)
	if rw1.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for discuss.kubernetes.io, got %d", rw1.Code)
	}

	// Blocked CONNECT request
	req2 := httptest.NewRequest(http.MethodConnect, "stackoverflow.com:443", nil)
	req2.Host = "stackoverflow.com:443"
	rw2 := httptest.NewRecorder()
	h.ServeHTTP(rw2, req2)
	if rw2.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for stackoverflow.com, got %d", rw2.Code)
	}

	// Stats endpoint
	req3 := httptest.NewRequest(http.MethodGet, "/__kf/stats", nil)
	rw3 := httptest.NewRecorder()
	h.ServeHTTP(rw3, req3)
	if rw3.Code != http.StatusOK {
		t.Fatalf("expected 200 from /__kf/stats, got %d", rw3.Code)
	}
	var st docsproxy.ProxyStats
	if err := json.Unmarshal(rw3.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if st.Blocked != 2 || len(st.Recent) != 2 {
		t.Fatalf("expected 2 blocked events, got %+v", st)
	}
}
