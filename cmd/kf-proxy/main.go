package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"kube-forge/internal/docsproxy"
)

func main() {
	rules := docsproxy.DefaultRules()
	if v := os.Getenv("KF_ALLOW_HOSTS"); v != "" {
		rules.AllowHosts = splitCSV(v)
	}
	if v := os.Getenv("KF_DENY_HOSTS"); v != "" {
		rules.DenyHosts = splitCSV(v)
	}
	if v := os.Getenv("KF_DENY_PATHS"); v != "" {
		rules.DenyPaths = splitCSV(v)
	}
	addr := os.Getenv("KF_PROXY_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:3128"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           docsproxy.NewHandler(rules),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("kf-proxy listening on %s (allow=%d denyHosts=%d denyPaths=%d)", addr, len(rules.AllowHosts), len(rules.DenyHosts), len(rules.DenyPaths))
	log.Fatal(srv.ListenAndServe())
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
