package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"baziclang/internal/registry"
)

func main() {
	defaultAddr := ":8787"
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		defaultAddr = ":" + p
	}
	addr := flag.String("addr", defaultAddr, "HTTP listen address (defaults to :$PORT or :8787)")
	dataDir := flag.String("data-dir", "./axiom-registry-data", "persistent registry storage directory (or AXIOM_REGISTRY_DATA_DIR)")
	seedDir := flag.String("seed-dir", "", "optional directory of official packages to seed on startup (or AXIOM_REGISTRY_SEED_DIR)")
	token := flag.String("token", "", "optional Bearer auth token for publish/yank/advisory endpoints (or AXIOM_REGISTRY_TOKEN)")
	publicURL := flag.String("public-url", "", "optional public base URL (or AXIOM_REGISTRY_PUBLIC_URL)")
	maxUploadMB := flag.Int64("max-upload-mb", 32, "maximum tarball upload size in MB")
	flag.Parse()

	dir := strings.TrimSpace(*dataDir)
	if envDir := strings.TrimSpace(os.Getenv("AXIOM_REGISTRY_DATA_DIR")); envDir != "" && dir == "./axiom-registry-data" {
		dir = envDir
	}
	seed := strings.TrimSpace(*seedDir)
	if seed == "" {
		seed = strings.TrimSpace(os.Getenv("AXIOM_REGISTRY_SEED_DIR"))
	}
	authToken := strings.TrimSpace(*token)
	if authToken == "" {
		authToken = strings.TrimSpace(os.Getenv("AXIOM_REGISTRY_TOKEN"))
	}
	pubURL := strings.TrimSpace(*publicURL)
	if pubURL == "" {
		pubURL = strings.TrimSpace(os.Getenv("AXIOM_REGISTRY_PUBLIC_URL"))
	}

	srv, err := registry.New(registry.Config{
		DataDir:     dir,
		AuthToken:   authToken,
		PublicURL:   pubURL,
		MaxUploadMB: *maxUploadMB,
	})
	if err != nil {
		log.Fatalf("axiom-registry init failed: %v", err)
	}

	if seed != "" {
		n, err := srv.SeedFromDir(seed)
		if err != nil {
			log.Printf("axiom-registry seed warning (%s): %v", seed, err)
		} else {
			fmt.Printf("Seeded %d official package(s) from %s\n", n, seed)
		}
	}

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
	}
	fmt.Printf("Axiom Registry listening on %s (data: %s, auth: %v)\n", *addr, dir, authToken != "")
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("axiom-registry server error: %v", err)
	}
}
