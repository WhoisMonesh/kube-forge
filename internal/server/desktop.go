package server

import (
	"net/http"
	"net/http/httputil"
	"strings"
)

const desktopPrefix = "/desktop"

// newDesktopProxy returns a gated reverse proxy to kf-desktop's noVNC server (:6080).
// Supports WebSocket upgrades seamlessly and refuses access when no session is running.
func newDesktopProxy(target string, unlocked func() bool) http.Handler {
	proxy := &httputil.ReverseProxy{
		FlushInterval: -1,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme = "http"
			pr.Out.URL.Host = target
			p := pr.In.URL.Path
			if rest, ok := strings.CutPrefix(p, desktopPrefix+"/"); ok {
				p = "/" + rest
			} else if p == desktopPrefix {
				p = "/"
			}
			pr.Out.URL.Path = p
			pr.Out.URL.RawPath = ""
			pr.Out.Host = ""
		},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == desktopPrefix {
			loc := desktopPrefix + "/"
			if r.URL.RawQuery != "" {
				loc += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, loc, http.StatusPermanentRedirect)
			return
		}
		if unlocked != nil && !unlocked() {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<!doctype html><html><body style="font-family:system-ui;background:#101728;color:#e6ecf5;display:flex;align-items:center;justify-content:center;height:100vh;margin:0"><div style="text-align:center;padding:2rem;border:1px solid #33405c;border-radius:12px;background:#182033"><h2>Desktop locked</h2><p style="color:#94a0b2">Start a hands-on exam session in kube-forge to unlock the Linux desktop and restricted docs browser.</p></div></body></html>`))
			return
		}
		proxy.ServeHTTP(w, r)
	})
}
