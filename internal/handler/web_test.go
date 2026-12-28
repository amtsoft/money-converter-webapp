// web_test.go uses Go's built-in net/http/httptest package to simulate real
// browser HTTP requests against our web handlers (/, /codes, and /convert).
//
// Because we substitute a fast in-memory mock for the external exchange-rate
// lookup (`h.getRate`), every HTTP test runs in milliseconds without needing
// internet access or a real ExchangeRate-API key.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amtsoft/money-converter/internal/converter"
)

// newTestHandler builds a Handler backed by the real index.html template and a
// small sample list of supported currencies so tests stay realistic and self-contained.
func newTestHandler(t *testing.T, rateFn func(apiKey, from, to string) (float64, error)) *Handler {
	t.Helper()

	templatePath := filepath.Join("..", "..", "cmd", "web", "templates", "index.html")
	sampleCodes := []converter.CurrencyCode{
		{Code: "USD", Name: "United States Dollar"},
		{Code: "EUR", Name: "Euro"},
		{Code: "GBP", Name: "Pound Sterling"},
	}

	h, err := NewHandler(templatePath, "test-api-key", sampleCodes)
	if err != nil {
		t.Fatalf("NewHandler failed: %v", err)
	}
	if rateFn != nil {
		h.getRate = rateFn
	}
	return h
}

// TestNewHandler_MissingTemplate ensures NewHandler returns an error cleanly
// instead of panicking when the HTML template file cannot be found.
func TestNewHandler_MissingTemplate(t *testing.T) {
	_, err := NewHandler("nonexistent/path/index.html", "test-api-key", nil)
	if err == nil {
		t.Fatal("expected error when template path does not exist, got nil")
	}
}

// TestServeIndex verifies that GET / renders index.html, unknown paths return 404,
// and non-GET requests return 405 Method Not Allowed.
func TestServeIndex(t *testing.T) {
	h := newTestHandler(t, nil)

	t.Run("GET root renders HTML page", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		h.ServeIndex(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "<title>Money Converter</title>") {
			t.Errorf("expected rendered HTML to contain page title, got: %s", rec.Body.String())
		}
	})

	t.Run("unknown path returns 404 Not Found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
		rec := httptest.NewRecorder()

		h.ServeIndex(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404 Not Found, got %d", rec.Code)
		}
	})

	t.Run("POST root returns 405 Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()

		h.ServeIndex(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("expected status 405 Method Not Allowed, got %d", rec.Code)
		}
	})
}

// TestServeCodes verifies GET /codes returns the cached currency list as JSON (TC-06).
func TestServeCodes(t *testing.T) {
	h := newTestHandler(t, nil)

	req := httptest.NewRequest(http.MethodGet, "/codes", nil)
	rec := httptest.NewRecorder()

	h.ServeCodes(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("expected JSON Content-Type, got %q", ct)
	}

	var got []converter.CurrencyCode
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode /codes JSON response: %v", err)
	}
	if len(got) != 3 || got[0].Code != "USD" || got[1].Code != "EUR" {
		t.Errorf("unexpected currency list returned: %+v", got)
	}
}

// TestServeConvert exercises valid conversions, same-currency conversions,
// validation failures (invalid amount, missing parameters, negative amounts,
// unsupported currency codes), and external API errors (TC-01 through TC-05).
func TestServeConvert(t *testing.T) {
	t.Run("TC-01 valid currency conversion returns 200 and JSON Result", func(t *testing.T) {
		var capturedAPIKey, capturedFrom, capturedTo string
		h := newTestHandler(t, func(apiKey, from, to string) (float64, error) {
			capturedAPIKey, capturedFrom, capturedTo = apiKey, from, to
			return 0.92, nil
		})

		req := httptest.NewRequest(http.MethodGet, "/convert?from=USD&to=EUR&amount=100", nil)
		rec := httptest.NewRecorder()

		h.ServeConvert(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d (%s)", rec.Code, rec.Body.String())
		}
		if capturedAPIKey != "test-api-key" || capturedFrom != "USD" || capturedTo != "EUR" {
			t.Errorf("unexpected arguments passed to getRate: key=%q from=%q to=%q", capturedAPIKey, capturedFrom, capturedTo)
		}

		var payload ConversionResponse
		if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode JSON response: %v", err)
		}
		if payload.Result != 92.00 {
			t.Errorf("expected Result 92.00, got %.2f", payload.Result)
		}
	})

	t.Run("TC-02 same-currency conversion returns exact amount without calling external API", func(t *testing.T) {
		apiCalled := false
		h := newTestHandler(t, func(apiKey, from, to string) (float64, error) {
			apiCalled = true
			return 0, errors.New("should not be called for same-currency conversion")
		})

		req := httptest.NewRequest(http.MethodGet, "/convert?from=USD&to=USD&amount=50", nil)
		rec := httptest.NewRecorder()

		h.ServeConvert(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d (%s)", rec.Code, rec.Body.String())
		}
		if apiCalled {
			t.Error("expected same-currency conversion to skip external API lookup")
		}

		var payload ConversionResponse
		if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode JSON response: %v", err)
		}
		if payload.Result != 50.00 {
			t.Errorf("expected Result 50.00, got %.2f", payload.Result)
		}
	})

	t.Run("TC-05 zero amount returns 200 and Result 0", func(t *testing.T) {
		h := newTestHandler(t, func(apiKey, from, to string) (float64, error) {
			return 0.92, nil
		})

		req := httptest.NewRequest(http.MethodGet, "/convert?from=USD&to=EUR&amount=0", nil)
		rec := httptest.NewRecorder()

		h.ServeConvert(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d (%s)", rec.Code, rec.Body.String())
		}

		var payload ConversionResponse
		if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode JSON response: %v", err)
		}
		if payload.Result != 0 {
			t.Errorf("expected Result 0, got %v", payload.Result)
		}
	})

	// Table of invalid client requests that should all return HTTP 400 Bad Request.
	invalidCases := []struct {
		name  string
		query string
	}{
		{name: "TC-03 non-numeric amount", query: "/convert?from=USD&to=EUR&amount=abc"},
		{name: "TC-04 missing 'to' parameter", query: "/convert?from=USD&amount=10"},
		{name: "missing 'from' parameter", query: "/convert?to=EUR&amount=10"},
		{name: "missing 'amount' parameter", query: "/convert?from=USD&to=EUR"},
		{name: "TC-05 negative amount", query: "/convert?from=USD&to=EUR&amount=-10"},
		{name: "malformed currency code", query: "/convert?from=US1&to=EUR&amount=10"},
		{name: "unsupported currency code", query: "/convert?from=ZZZ&to=EUR&amount=10"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestHandler(t, func(apiKey, from, to string) (float64, error) {
				t.Error("external rate API should not be called for invalid input")
				return 0, nil
			})

			req := httptest.NewRequest(http.MethodGet, tc.query, nil)
			rec := httptest.NewRecorder()

			h.ServeConvert(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("expected status 400 Bad Request for %s, got %d (%s)", tc.query, rec.Code, rec.Body.String())
			}
		})
	}

	t.Run("upstream exchange rate API error returns 502 Bad Gateway", func(t *testing.T) {
		h := newTestHandler(t, func(apiKey, from, to string) (float64, error) {
			return 0, errors.New("upstream service unavailable")
		})

		req := httptest.NewRequest(http.MethodGet, "/convert?from=USD&to=EUR&amount=100", nil)
		rec := httptest.NewRecorder()

		h.ServeConvert(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Errorf("expected status 502 Bad Gateway, got %d", rec.Code)
		}
	})
}
