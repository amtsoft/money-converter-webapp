// Package converter contains the core currency conversion domain logic and the
// functions that communicate with the external ExchangeRate-API service.
//
// Keeping this logic inside internal/converter separates currency rules and
// external API communication from HTTP routing and HTML rendering (which live
// in internal/handler).
package converter

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// defaultAPIBaseURL is the root address of the ExchangeRate-API v6 service.
const defaultAPIBaseURL = "https://v6.exchangerate-api.com/v6"

// defaultHTTPTimeout limits how long we wait for the external API to reply.
// Without a timeout, a slow or unresponsive external service could hang our server.
const defaultHTTPTimeout = 10 * time.Second

// Named validation errors describe the exact input problems that can happen
// during currency conversion. Callers (such as HTTP handlers and unit tests)
// can inspect these errors using errors.Is to return clear feedback.
var (
	// ErrInvalidAmount indicates an amount is not a real finite number (NaN or Infinity).
	ErrInvalidAmount = errors.New("amount must be a valid finite number")

	// ErrNegativeAmount indicates the user supplied an amount less than zero.
	ErrNegativeAmount = errors.New("amount cannot be negative")

	// ErrInvalidRate indicates the exchange rate is zero, negative, or not a finite number.
	ErrInvalidRate = errors.New("exchange rate must be a positive finite number")

	// ErrInvalidCurrencyCode indicates a currency code is not a valid 3-letter ISO 4217 code.
	ErrInvalidCurrencyCode = errors.New("currency code must be a 3-letter ISO code")
)

// ConversionRequest holds all input details for a single currency conversion.
// Every field (Amount, FromCurrency, ToCurrency) is populated by the HTTP handler
// so validation and conversion operate on one complete, self-describing structure.
type ConversionRequest struct {
	// Amount is the numeric amount of money to convert (must be >= 0).
	Amount float64

	// FromCurrency is the 3-letter source currency code (for example, "USD").
	FromCurrency string

	// ToCurrency is the 3-letter destination currency code (for example, "EUR").
	ToCurrency string
}

// APIResponse maps the JSON payload returned by ExchangeRate-API's
// "/pair/{from}/{to}" endpoint into Go fields.
type APIResponse struct {
	Result         string  `json:"result"`
	ConversionRate float64 `json:"conversion_rate"`
	ErrorType      string  `json:"error-type"`
}

// CurrencyCode represents a single supported currency: its 3-letter ISO code
// and its full human-readable name.
//
// Note: Field names ("Code" and "Name") match the exact JSON keys read by public/app.js.
type CurrencyCode struct {
	Code string
	Name string
}

// SupportedCodesResponse maps the JSON payload returned by ExchangeRate-API's
// "/codes" endpoint into Go fields.
type SupportedCodesResponse struct {
	Result         string     `json:"result"`
	SupportedCodes [][]string `json:"supported_codes"`
	ErrorType      string     `json:"error-type"`
}

// NormalizeCurrencyCode removes surrounding whitespace and converts a currency
// code to uppercase (for example, " usd " becomes "USD").
func NormalizeCurrencyCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// ValidateCurrencyCode verifies that a currency code is exactly 3 ASCII letters
// (such as "USD", "EUR", or "JPY"), matching the international ISO 4217 standard.
func ValidateCurrencyCode(code string) error {
	normalized := NormalizeCurrencyCode(code)
	if len(normalized) != 3 {
		return fmt.Errorf("%w: got %q", ErrInvalidCurrencyCode, code)
	}
	for i := 0; i < len(normalized); i++ {
		ch := normalized[i]
		if ch < 'A' || ch > 'Z' {
			return fmt.Errorf("%w: got %q", ErrInvalidCurrencyCode, code)
		}
	}
	return nil
}

// ValidateRequest checks that every field in a ConversionRequest is valid before
// performing any external API call or calculation.
func ValidateRequest(req ConversionRequest) error {
	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) {
		return ErrInvalidAmount
	}
	if req.Amount < 0 {
		return ErrNegativeAmount
	}
	if err := ValidateCurrencyCode(req.FromCurrency); err != nil {
		return fmt.Errorf("invalid source currency: %w", err)
	}
	if err := ValidateCurrencyCode(req.ToCurrency); err != nil {
		return fmt.Errorf("invalid target currency: %w", err)
	}
	return nil
}

// RoundToCents rounds a decimal number to 2 decimal places (standard half-away-from-zero).
//
// Computers store floating-point numbers in binary, which can produce tiny
// artifacts like 114.99999999999999 instead of 115.00, or "-0.00".
// Rounding cleanly prevents those glitches from reaching the user interface.
func RoundToCents(value float64) float64 {
	rounded := math.Round(value*100) / 100
	if rounded == 0 {
		// Normalize IEEE-754 negative zero (-0.0) to plain 0.
		return 0
	}
	return rounded
}

// Convert validates the conversion inputs and exchange rate, multiplies the
// amount by the exchange rate, and returns the result rounded to 2 decimal places.
func Convert(req ConversionRequest, rate float64) (float64, error) {
	if err := ValidateRequest(req); err != nil {
		return 0, err
	}
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return 0, ErrInvalidRate
	}

	rawResult := req.Amount * rate
	if math.IsNaN(rawResult) || math.IsInf(rawResult, 0) {
		return 0, ErrInvalidAmount
	}

	return RoundToCents(rawResult), nil
}

// GetRate performs an HTTP GET request to ExchangeRate-API to retrieve the
// current exchange rate between two 3-letter currency codes (from -> to).
func GetRate(apiKey, from, to string) (float64, error) {
	if err := ValidateCurrencyCode(from); err != nil {
		return 0, fmt.Errorf("invalid source currency: %w", err)
	}
	if err := ValidateCurrencyCode(to); err != nil {
		return 0, fmt.Errorf("invalid target currency: %w", err)
	}

	// Safely escape path segments when constructing the remote API URL.
	endpoint := fmt.Sprintf(
		"%s/%s/pair/%s/%s",
		defaultAPIBaseURL,
		url.PathEscape(apiKey),
		url.PathEscape(NormalizeCurrencyCode(from)),
		url.PathEscape(NormalizeCurrencyCode(to)),
	)

	// Use an HTTP client with a timeout so slow network responses cannot block forever.
	client := &http.Client{Timeout: defaultHTTPTimeout}
	resp, err := client.Get(endpoint)
	if err != nil {
		return 0, fmt.Errorf("failed to contact exchange rate API: %w", err)
	}
	// Close the response body when this function returns to avoid leaking network resources.
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	var result APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode exchange rate response: %w", err)
	}

	// Check the API's own status field in case it reports an error (e.g., invalid key).
	if result.Result != "" && result.Result != "success" {
		return 0, fmt.Errorf("API error: %s", result.ErrorType)
	}
	if result.ConversionRate <= 0 {
		return 0, fmt.Errorf("%w: got %v", ErrInvalidRate, result.ConversionRate)
	}

	return result.ConversionRate, nil
}

// GetSupportedCodes fetches the complete list of currencies supported by
// ExchangeRate-API. It is called once at startup so the app can cache the list
// in memory rather than calling the external API on every page load.
func GetSupportedCodes(apiKey string) ([]CurrencyCode, error) {
	endpoint := fmt.Sprintf("%s/%s/codes", defaultAPIBaseURL, url.PathEscape(apiKey))

	client := &http.Client{Timeout: defaultHTTPTimeout}
	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch supported currency codes: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	var result SupportedCodesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode supported codes response: %w", err)
	}

	if result.Result != "" && result.Result != "success" {
		return nil, fmt.Errorf("API error: %s", result.ErrorType)
	}

	// Transform each 2-element array (e.g., ["USD", "United States Dollar"])
	// into a clearly typed CurrencyCode struct.
	codes := make([]CurrencyCode, 0, len(result.SupportedCodes))
	for _, pair := range result.SupportedCodes {
		if len(pair) == 2 {
			codes = append(codes, CurrencyCode{
				Code: pair[0],
				Name: pair[1],
			})
		}
	}

	return codes, nil
}
