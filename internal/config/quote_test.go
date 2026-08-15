package config

import "testing"

func TestQuoteString_EscapesSingleQuote(t *testing.T) {
	got := QuoteString(nil, "O'Brien")
	if got != "'O''Brien'" {
		t.Fatalf("QuoteString(O'Brien)=%q, want 'O''Brien'", got)
	}
}
