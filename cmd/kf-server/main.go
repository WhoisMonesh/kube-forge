package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"kube-forge/internal/server"
)

func main() {
	listen := envOr("KF_LISTEN", "127.0.0.1:8090")
	workers, _ := strconv.Atoi(envOr("KF_GRADE_WORKERS", "4"))
	shell := strings.Fields(envOr("KF_SHELL", "bash"))
	kubeconfig := detectKubeconfig()

	srv, err := server.New(server.Config{
		BanksDir:     envOr("KF_BANKS_DIR", "banks"),
		StateDir:     envOr("KF_STATE_DIR", ".data"),
		StaticDir:    envOr("KF_STATIC_DIR", "web/dist"),
		Kubeconfig:   kubeconfig,
		DesktopAddr:  os.Getenv("KF_DESKTOP_ADDR"),
		OpenerAddr:   os.Getenv("KF_OPENER_ADDR"),
		ProxyAddr:    os.Getenv("KF_PROXY_ADDR"),
		ShellCmd:     shell,
		GradeWorkers: workers,
		Profile:      envOr("KF_PROFILE", "lite"),
	})
	if err != nil {
		log.Fatalf("kf-server: %v", err)
	}
	hs := &http.Server{
		Addr:              listen,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("kube-forge listening on http://%s (profile=%s, workers=%d, kubeconfig=%s)", listen, envOr("KF_PROFILE", "lite"), workers, envOrVal(kubeconfig, "none"))
	log.Fatal(hs.ListenAndServe())
}

func detectKubeconfig() string {
	if kc := os.Getenv("KUBECONFIG"); kc != "" {
		return kc
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	candidates := []string{
		filepath.Join(home, ".kube-forge-apple", "kube", "kubeconfig-host.yaml"),
		filepath.Join(home, ".kube", "config"),
	}
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

func envOrVal(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
