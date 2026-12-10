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
	addr := flag.String("addr", ":8787", "HTTP listen address")
	dataDir := flag.String("data-dir", "./axiom-registry-data", "persistent registry storage directory")
	token := flag.String("token", "", "optional Bearer auth token for publish/yank/advisory endpoints (or AXIOM_REGISTRY_TOKEN)")
	publicURL := flag.String("public-url", "", "optional public base URL (e.g. https://registry.example.com)")
	maxUploadMB := flag.Int64("max-upload-mb", 32, "maximum tarball upload size in MB")
	flag.Parse()

	authToken := strings.TrimSpace(*token)
	if authToken == "" {
		authToken = strings.TrimSpace(os.Getenv("AXIOM_REGISTRY_TOKEN"))
	}

	srv, err := registry.New(registry.Config{
		DataDir:     *dataDir,
		AuthToken:   authToken,
		PublicURL:   *publicURL,
		MaxUploadMB: *maxUploadMB,
	})
	if err != nil {
		log.Fatalf("axiom-registry init failed: %v", err)
	}

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
	}
	fmt.Printf("Axiom Registry listening on %s (data: %s, auth: %v)\n", *addr, *dataDir, authToken != "")
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("axiom-registry server error: %v", err)
	}
}
