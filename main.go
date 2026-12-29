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
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	codes, err := converter.GetSupportedCodes(cfg.APIKey)
	if err != nil {
		log.Fatalf("Failed to fetch supported currency codes: %v", err)
	}

	h, err := handler.NewHandler("cmd/web/templates/index.html", cfg.APIKey, codes)
	if err != nil {
		log.Fatalf("Failed to initialize web handler: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", h.ServeIndex)
	mux.HandleFunc("/codes", h.ServeCodes)
	mux.HandleFunc("/convert", h.ServeConvert)

	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

	addr := ":" + cfg.Port
	fmt.Printf("Starting money converter server on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
