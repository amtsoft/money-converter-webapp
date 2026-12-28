// logic_test.go contains table-driven unit tests for the core currency
// conversion math and input validation in logic.go.
//
// Why "table-driven" tests?
// In Go, listing test inputs and expected outcomes in a structured table makes
// it easy for anyone (even a non-specialist) to read every scenario at a glance
// and add new edge cases in a single line.
package converter

import (
	"errors"
	"math"
	"testing"
)

// TestConvert exercises converter.Convert across valid positive conversions,
// same-currency conversions, zero amounts, negative amounts, floating-point
// rounding precision, invalid rates, and malformed currency codes.
func TestConvert(t *testing.T) {
	testCases := []struct {
		name      string
		req       ConversionRequest
		rate      float64
		want      float64
		wantErrIs error
	}{
		{
			name: "valid positive USD to EUR conversion",
			req:  ConversionRequest{Amount: 100, FromCurrency: "USD", ToCurrency: "EUR"},
			rate: 0.92,
			want: 92.00,
		},
		{
			name: "valid decimal amount GBP to USD",
			req:  ConversionRequest{Amount: 12.50, FromCurrency: "GBP", ToCurrency: "USD"},
			rate: 1.28,
			want: 16.00,
		},
		{
			name: "same-currency 1:1 conversion",
			req:  ConversionRequest{Amount: 50, FromCurrency: "USD", ToCurrency: "USD"},
			rate: 1.0,
			want: 50.00,
		},
		{
			name: "zero amount returns exact 0.00",
			req:  ConversionRequest{Amount: 0, FromCurrency: "USD", ToCurrency: "EUR"},
			rate: 0.92,
			want: 0.00,
		},
		{
			name: "lowercase and spaced currency codes are accepted",
			req:  ConversionRequest{Amount: 25, FromCurrency: " usd ", ToCurrency: " eur "},
			rate: 0.80,
			want: 20.00,
		},
		{
			name: "IEEE-754 floating-point precision artifact is rounded cleanly",
			// Without rounding, 100 * 1.15 in float64 equals 114.99999999999999.
			req:  ConversionRequest{Amount: 100, FromCurrency: "USD", ToCurrency: "CAD"},
			rate: 1.15,
			want: 115.00,
		},
		{
			name: "rounds half up to nearest cent",
			req:  ConversionRequest{Amount: 100, FromCurrency: "USD", ToCurrency: "EUR"},
			rate: 0.92555,
			want: 92.56,
		},
		{
			name: "rounds down below half cent",
			req:  ConversionRequest{Amount: 100, FromCurrency: "USD", ToCurrency: "EUR"},
			rate: 0.92554,
			want: 92.55,
		},
		{
			name:      "negative amount is rejected",
			req:       ConversionRequest{Amount: -10, FromCurrency: "USD", ToCurrency: "EUR"},
			rate:      0.92,
			wantErrIs: ErrNegativeAmount,
		},
		{
			name:      "NaN amount is rejected",
			req:       ConversionRequest{Amount: math.NaN(), FromCurrency: "USD", ToCurrency: "EUR"},
			rate:      0.92,
			wantErrIs: ErrInvalidAmount,
		},
		{
			name:      "infinite amount is rejected",
			req:       ConversionRequest{Amount: math.Inf(1), FromCurrency: "USD", ToCurrency: "EUR"},
			rate:      0.92,
			wantErrIs: ErrInvalidAmount,
		},
		{
			name:      "zero exchange rate is rejected",
			req:       ConversionRequest{Amount: 100, FromCurrency: "USD", ToCurrency: "EUR"},
			rate:      0,
			wantErrIs: ErrInvalidRate,
		},
		{
			name:      "negative exchange rate is rejected",
			req:       ConversionRequest{Amount: 100, FromCurrency: "USD", ToCurrency: "EUR"},
			rate:      -0.92,
			wantErrIs: ErrInvalidRate,
		},
		{
			name:      "empty source currency code is rejected",
			req:       ConversionRequest{Amount: 100, FromCurrency: "", ToCurrency: "EUR"},
			rate:      0.92,
			wantErrIs: ErrInvalidCurrencyCode,
		},
		{
			name:      "too-short target currency code is rejected",
			req:       ConversionRequest{Amount: 100, FromCurrency: "USD", ToCurrency: "EU"},
			rate:      0.92,
			wantErrIs: ErrInvalidCurrencyCode,
		},
		{
			name:      "numeric characters in currency code are rejected",
			req:       ConversionRequest{Amount: 100, FromCurrency: "US1", ToCurrency: "EUR"},
			rate:      0.92,
			wantErrIs: ErrInvalidCurrencyCode,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Convert(tc.req, tc.rate)

			if tc.wantErrIs != nil {
				if err == nil {
					t.Fatalf("expected error %v, but got nil (result=%v)", tc.wantErrIs, got)
				}
				if !errors.Is(err, tc.wantErrIs) {
					t.Errorf("expected error matching %v, got: %v", tc.wantErrIs, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("Convert(%+v, %v) = %.4f, want %.4f", tc.req, tc.rate, got, tc.want)
			}
		})
	}
}
