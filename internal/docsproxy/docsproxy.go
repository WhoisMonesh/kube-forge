package docsproxy

import (
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type AuditEvent struct {
	Time    time.Time `json:"time"`
	Method  string    `json:"method"`
	Host    string    `json:"host"`
	Path    string    `json:"path,omitempty"`
	Allowed bool      `json:"allowed"`
}

type ProxyStats struct {
	Allowed int          `json:"allowed"`
	Blocked int          `json:"blocked"`
	Recent  []AuditEvent `json:"recent"`
}

// Rules enforces BOTH allowlist and deny-override matching (host suffix + URL path prefix).
// Fixes the classic leak where allowing kubernetes.io also permits discuss.kubernetes.io.
type Rules struct {
	AllowHosts []string
	DenyHosts  []string
	DenyPaths  []string // e.g. "kubernetes.io/blog", "kubernetes.io/case-studies"
}

func DefaultRules() Rules {
	return Rules{
		AllowHosts: []string{
			"kubernetes.io",
			"helm.sh",
			"gateway-api.sigs.k8s.io",
			"falco.org",
			"aquasecurity.github.io",
			"fonts.googleapis.com",
			"fonts.gstatic.com",
		},
		DenyHosts: []string{
			"discuss.kubernetes.io",
			"slack.k8s.io",
		},
		DenyPaths: []string{
			"kubernetes.io/blog",
			"kubernetes.io/careers",
		},
	}
}

func normalizeHost(hostport string) string {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	return strings.ToLower(strings.Trim(strings.TrimSpace(host), "."))
}

func matchDomain(host, pattern string) bool {
	pattern = strings.ToLower(strings.Trim(strings.TrimSpace(pattern), "."))
	return pattern != "" && (host == pattern || strings.HasSuffix(host, "."+pattern))
}

// AllowedHost checks host-level deny-overrides before checking allowlist.
func (r Rules) AllowedHost(hostport string) bool {
	host := normalizeHost(hostport)
	if host == "" {
		return false
	}
	for _, d := range r.DenyHosts {
		if matchDomain(host, d) {
			return false
		}
	}
	for _, a := range r.AllowHosts {
		if matchDomain(host, a) {
			return true
		}
	}
	return false
}

// AllowedURL checks both host allow/deny rules and path-prefix deny-overrides (for plain HTTP).
func (r Rules) AllowedURL(hostport, path string) bool {
	if !r.AllowedHost(hostport) {
		return false
	}
	host := normalizeHost(hostport)
	cleanPath := strings.TrimPrefix(path, "/")
	for _, dp := range r.DenyPaths {
		dp = strings.ToLower(strings.TrimSpace(dp))
		slash := strings.IndexByte(dp, '/')
		if slash <= 0 {
			continue
		}
		dpHost, dpPrefix := dp[:slash], strings.TrimPrefix(dp[slash+1:], "/")
		if matchDomain(host, dpHost) && (cleanPath == dpPrefix || strings.HasPrefix(cleanPath, dpPrefix+"/")) {
			return false
		}
	}
	return true
}

func NewHandler(rules Rules) http.Handler {
	return &handler{rules: rules}
}

type handler struct {
	rules   Rules
	mu      sync.Mutex
	allowed int
	blocked int
	recent  []AuditEvent
}

const maxAuditEvents = 50

func (h *handler) record(method, host, path string, allowed bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if allowed {
		h.allowed++
	} else {
		h.blocked++
	}
	ev := AuditEvent{
		Time:    time.Now().UTC(),
		Method:  method,
		Host:    normalizeHost(host),
		Path:    path,
		Allowed: allowed,
	}
	h.recent = append([]AuditEvent{ev}, h.recent...)
	if len(h.recent) > maxAuditEvents {
		h.recent = h.recent[:maxAuditEvents]
	}
}

func (h *handler) snapshot() ProxyStats {
	h.mu.Lock()
	defer h.mu.Unlock()
	cp := make([]AuditEvent, len(h.recent))
	copy(cp, h.recent)
	return ProxyStats{
		Allowed: h.allowed,
		Blocked: h.blocked,
		Recent:  cp,
	}
}

var hopByHop = []string{
	"Connection", "Proxy-Connection", "Keep-Alive",
	"Proxy-Authenticate", "Proxy-Authorization",
	"TE", "Trailer", "Transfer-Encoding", "Upgrade",
}

func stripHopByHop(h http.Header) {
	for _, v := range h.Values("Connection") {
		for _, k := range strings.Split(v, ",") {
			if t := strings.TrimSpace(k); t != "" {
				h.Del(t)
			}
		}
	}
	for _, k := range hopByHop {
		h.Del(k)
	}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		h.handleConnect(w, r)
		return
	}
	if !r.URL.IsAbs() {
		if r.Method == http.MethodGet && r.URL.Path == "/__kf/stats" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(h.snapshot())
			return
		}
		http.Error(w, "kf-proxy: absolute URL required", http.StatusBadRequest)
		return
	}
	if !h.rules.AllowedURL(r.Host, r.URL.Path) {
		h.record(r.Method, r.Host, r.URL.Path, false)
		log.Printf("kf-proxy blocked host=%s path=%s", r.Host, r.URL.Path)
		http.Error(w, "blocked by kube-forge docs policy", http.StatusForbidden)
		return
	}
	h.record(r.Method, r.Host, r.URL.Path, true)
	out := r.Clone(r.Context())
	out.RequestURI = ""
	stripHopByHop(out.Header)
	resp, err := http.DefaultTransport.RoundTrip(out)
	if err != nil {
		http.Error(w, "upstream error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	stripHopByHop(resp.Header)
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func (h *handler) handleConnect(w http.ResponseWriter, r *http.Request) {
	if !h.rules.AllowedHost(r.Host) {
		h.record(r.Method, r.Host, "", false)
		log.Printf("kf-proxy blocked CONNECT host=%s", r.Host)
		http.Error(w, "blocked by kube-forge docs policy", http.StatusForbidden)
		return
	}
	h.record(r.Method, r.Host, "", true)
	dst, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		http.Error(w, "upstream dial failed", http.StatusBadGateway)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		_ = dst.Close()
		http.Error(w, "hijacking unsupported", http.StatusInternalServerError)
		return
	}
	src, brw, err := hj.Hijack()
	if err != nil {
		_ = dst.Close()
		return
	}
	defer src.Close()
	defer dst.Close()

	if _, err := src.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		return
	}
	if n := brw.Reader.Buffered(); n > 0 {
		_, _ = io.CopyN(dst, brw.Reader, int64(n))
	}
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(dst, src)
		if cw, ok := dst.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		close(done)
	}()
	_, _ = io.Copy(src, dst)
	if cw, ok := src.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
	}
	<-done
}
