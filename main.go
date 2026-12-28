// Package main is the thin entry point that starts the money converter web app.
//
// Following the Separation of Concerns principle, main() does NOT contain
// configuration parsing, exchange-rate math, template parsing, or HTTP handler
// logic directly. Instead, it wires together dedicated internal packages in
// clear, readable steps:
//   1. Load & validate startup settings        (internal/config)
//   2. Fetch supported currency codes once     (internal/converter)
//   3. Initialize HTML template & HTTP routes  (internal/handler)
//   4. Register routes on a dedicated ServeMux and start the web server.
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/amtsoft/money-converter/internal/config"
	"github.com/amtsoft/money-converter/internal/converter"
	"github.com/amtsoft/money-converter/internal/handler"
)

func main() {
	// Step 1: Load environment configuration (.env or shell variables) and verify API_KEY exists.
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Step 2: Fetch the list of supported currency codes once at startup so the
	// web handler can serve them instantly from memory on every /codes request.
	codes, err := converter.GetSupportedCodes(cfg.APIKey)
	if err != nil {
		log.Fatalf("Failed to fetch supported currency codes: %v", err)
	}

	// Step 3: Parse the HTML template once and build the HTTP handler struct.
	h, err := handler.NewHandler("cmd/web/templates/index.html", cfg.APIKey, codes)
	if err != nil {
		log.Fatalf("Failed to initialize web handler: %v", err)
	}

	// Step 4: Create a dedicated HTTP router (ServeMux) instead of using Go's
	// global default router, keeping route registration explicit and self-contained.
	mux := http.NewServeMux()
	mux.HandleFunc("/", h.ServeIndex)
	mux.HandleFunc("/codes", h.ServeCodes)
	mux.HandleFunc("/convert", h.ServeConvert)

	// Serve all static browser assets (app.js, style.css) from the ./public folder.
	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

	// Step 5: Start listening for incoming browser requests on the configured port.
	addr := ":" + cfg.Port
	fmt.Printf("Starting money converter server on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
