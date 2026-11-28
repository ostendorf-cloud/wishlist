// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import "testing"

func TestParsePrice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		in           string
		wantCents    int64
		wantCurrency string
		wantOK       bool
	}{
		{"plain integer", "12", 1200, "", true},
		{"dot decimal", "12.99", 1299, "", true},
		{"comma decimal", "12,99", 1299, "", true},
		{"one decimal digit", "12,5", 1250, "", true},
		{"german thousands and comma", "1.299,00", 129900, "", true},
		{"english thousands and dot", "1,299.00", 129900, "", true},
		{"three digits after a dot group thousands", "1.234", 123400, "", true},
		{"three digits after a comma group thousands", "1,234", 123400, "", true},
		{"repeated separator groups thousands", "1.234.567", 123456700, "", true},
		{"euro sign after", "12,99 €", 1299, "EUR", true},
		{"euro sign before", "€ 12,99", 1299, "EUR", true},
		{"pound sign", "£7.50", 750, "GBP", true},
		{"dollar sign", "$ 1,299.99", 129999, "USD", true},
		{"iso code before", "EUR 12,99", 1299, "EUR", true},
		{"iso code after", "12.99 CHF", 1299, "CHF", true},
		{"unknown upper case word is no currency", "NEU 12,99", 1299, "", true},
		{"lower case word is no currency", "ab 12,99", 1299, "", true},
		{"rounds half up", "10.0050", 1001, "", true},
		{"rounds down below half", "10.0049", 1000, "", true},
		{"leading zeros", "007,50", 750, "", true},
		{"trailing separator", "12.", 1200, "", true},
		{"surrounding space", "  12,99  ", 1299, "", true},
		{"smallest price", "0.01", 1, "", true},
		{"largest price", "10000000.00", 1_000_000_000, "", true},

		{"empty", "", 0, "", false},
		{"no digits", "on request", 0, "", false},
		{"zero", "0,00", 0, "", false},
		{"zero with currency keeps the currency", "0,00 €", 0, "EUR", false},
		{"negative", "-12,99", 0, "", false},
		{"negative after a space", "- 12,99", 0, "", false},
		{"above the cap", "10000000.01", 0, "", false},
		{"too many digits", "123456789012345678901234", 0, "", false},
		{"text after the number is ignored", "1.234,5 inkl. MwSt.", 123450, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cents, currency, ok := parsePrice(tt.in)
			if ok != tt.wantOK || cents != tt.wantCents || currency != tt.wantCurrency {
				t.Errorf("parsePrice(%q) = %d, %q, %v; want %d, %q, %v",
					tt.in, cents, currency, ok, tt.wantCents, tt.wantCurrency, tt.wantOK)
			}
		})
	}
}

func TestParseJSONNumber(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		in        string
		wantCents int64
		wantOK    bool
	}{
		{"integer", "49", 4900, true},
		{"decimal", "49.9", 4990, true},
		{"float noise rounds", "19.989999999", 1999, true},
		{"exponent", "1.5e2", 15000, true},
		{"zero", "0", 0, false},
		{"negative", "-3", 0, false},
		{"not a number", "free", 0, false},
		{"not finite", "NaN", 0, false},
		{"infinite", "Inf", 0, false},
		{"above the cap", "1e12", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cents, ok := parseJSONNumber(tt.in)
			if ok != tt.wantOK || cents != tt.wantCents {
				t.Errorf("parseJSONNumber(%q) = %d, %v; want %d, %v", tt.in, cents, ok, tt.wantCents, tt.wantOK)
			}
		})
	}
}

func TestNormalizeCurrency(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"EUR", "EUR"},
		{" eur ", "EUR"},
		{"", ""},
		{"EU", ""},
		{"EURO", ""},
		{"E1R", ""},
		{"€", ""},
		{"<s>", ""},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			if got := normalizeCurrency(tt.in); got != tt.want {
				t.Errorf("normalizeCurrency(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
