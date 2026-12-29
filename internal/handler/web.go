package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/amtsoft/money-converter/internal/converter"
)

// PageData holds data passed into the HTML page template (cmd/web/templates/index.html).
// Keeping PageData separate from ConversionResponse 
type PageData struct {
	Title string
}

type ConversionResponse struct {
	Result float64 `json:"Result"`
}

// Handler groups all dependencies needed to serve HTTP requests.
// Storing dependencies on a struct avoids global state and makes each HTTP
// route easy to test in isolation 
type Handler struct {
	tmpl *template.Template

	apiKey string

	codes []converter.CurrencyCode

	supportedCodeSet map[string]struct{}

	getRate func(apiKey, from, to string) (float64, error)
}

func NewHandler(templatePath, apiKey string, codes []converter.CurrencyCode) (*Handler, error) {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML template %q: %w", templatePath, err)
	}

	// Make a defensive copy of the currency codes slice and build a lookup set
	// of normalized uppercase currency codes for quick validation on /convert.
	codesCopy := make([]converter.CurrencyCode, len(codes))
	copy(codesCopy, codes)

	codeSet := make(map[string]struct{}, len(codesCopy))
	for _, c := range codesCopy {
		codeSet[converter.NormalizeCurrencyCode(c.Code)] = struct{}{}
	}

	return &Handler{
		tmpl:             tmpl,
		apiKey:           apiKey,
		codes:            codesCopy,
		supportedCodeSet: codeSet,
		getRate:          converter.GetRate,
	}, nil
}

// ServeIndex handles GET / by rendering the pre-parsed index.html page.
func (h *Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Render into a temporary buffer first. If anything fails while executing the
	// template, we can send a clean HTTP 500 error instead of half-rendered HTML.
	var buf bytes.Buffer
	pageData := PageData{Title: "Money Converter"}
	if err := h.tmpl.Execute(&buf, pageData); err != nil {
		log.Printf("template execute error: %v", err)
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("template write error: %v", err)
	}
}

// ServeCodes handles GET /codes and returns the cached supported currency list as JSON.
func (h *Handler) ServeCodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(h.codes); err != nil {
		log.Printf("codes encode error: %v", err)
	}
}


func (h *Handler) ServeConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()
	rawAmount := strings.TrimSpace(query.Get("amount"))
	from := converter.NormalizeCurrencyCode(query.Get("from"))
	to := converter.NormalizeCurrencyCode(query.Get("to"))

	// Ensure all three required query parameters were provided.
	if rawAmount == "" {
		http.Error(w, "Missing required query parameter: amount", http.StatusBadRequest)
		return
	}
	if from == "" || to == "" {
		http.Error(w, "Missing required query parameters: from and to currencies are required", http.StatusBadRequest)
		return
	}

	amount, err := strconv.ParseFloat(rawAmount, 64)
	if err != nil {
		http.Error(w, "Amount must be a valid number", http.StatusBadRequest)
		return
	}

	req := converter.ConversionRequest{
		Amount:       amount,
		FromCurrency: from,
		ToCurrency:   to,
	}

	if err := converter.ValidateRequest(req); err != nil {
		http.Error(w, userFriendlyValidationMessage(err), http.StatusBadRequest)
		return
	}

	// If the server loaded a supported currency list, reject unrecognized currency codes early.
	if len(h.supportedCodeSet) > 0 {
		if _, ok := h.supportedCodeSet[from]; !ok {
			http.Error(w, fmt.Sprintf("Unsupported source currency: %s", from), http.StatusBadRequest)
			return
		}
		if _, ok := h.supportedCodeSet[to]; !ok {
			http.Error(w, fmt.Sprintf("Unsupported target currency: %s", to), http.StatusBadRequest)
			return
		}
	}

	// Converting a currency to itself (e.g., 50 USD -> USD) always uses a 1:1 rate,
	// so we skip the external API request and save time and API quota.
	rate := 1.0
	if from != to {
		rate, err = h.getRate(h.apiKey, from, to)
		if err != nil {
			log.Printf("GetRate error (%s -> %s): %v", from, to, err)
			http.Error(w, "Failed to fetch exchange rate", http.StatusBadGateway)
			return
		}
	}

	result, err := converter.Convert(req, rate)
	if err != nil {
		log.Printf("Convert error: %v", err)
		http.Error(w, userFriendlyValidationMessage(err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(ConversionResponse{Result: result}); err != nil {
		log.Printf("convert encode error: %v", err)
	}
}

// userFriendlyValidationMessage turns internal validation errors into clear,
// plain-English messages suitable for displaying in the browser.
func userFriendlyValidationMessage(err error) string {
	switch {
	case errors.Is(err, converter.ErrNegativeAmount):
		return "Amount cannot be negative"
	case errors.Is(err, converter.ErrInvalidAmount):
		return "Amount must be a valid number"
	case errors.Is(err, converter.ErrInvalidCurrencyCode):
		return "Currency codes must be valid 3-letter ISO codes (for example, USD or EUR)"
	default:
		return "Invalid conversion request"
	}
}
