package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	addr := os.Getenv("KF_OPENER_LISTEN")
	if addr == "" {
		addr = ":6081"
	}
	display := os.Getenv("DISPLAY")
	if display == "" {
		display = ":1"
	}
	user := os.Getenv("KF_DESKTOP_USER")
	if user == "" {
		user = "candidate"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /open", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		u, err := url.Parse(strings.TrimSpace(req.URL))
		if err != nil || u.Scheme != "https" || u.Host == "" {
			http.Error(w, "only valid https URLs are permitted", http.StatusBadRequest)
			return
		}
		// Never interpolate URL into a shell string; pass as argv directly to firefox-esr.
		cmd := exec.Command("su", "-", user, "-c",
			`DISPLAY="$1" nohup firefox-esr --new-tab "$2" >/dev/null 2>&1 &`,
			"_", display, u.String(),
		)
		if err := cmd.Run(); err != nil {
			log.Printf("kf-opener: launch failed: %v", err)
			http.Error(w, "failed to launch firefox", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("kf-opener listening on %s (display=%s user=%s)", addr, display, user)
	log.Fatal(srv.ListenAndServe())
}
