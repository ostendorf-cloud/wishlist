// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package sharetoken

import (
	"strings"
	"testing"
)

func TestANewTokenIsValidAndDiffersFromTheNext(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if !Valid(a) || !Valid(b) {
		t.Errorf("tokens %q and %q are not valid", a, b)
	}
	if a == b {
		t.Error("two tokens are equal")
	}
}

func TestValidRefusesWhatNoTokenLooksLike(t *testing.T) {
	good := strings.Repeat("a", Length)
	tests := []struct {
		name  string
		token string
		want  bool
	}{
		{"all letters", good, true},
		{"url safe symbols", strings.Repeat("-_", Length/2), true},
		{"empty", "", false},
		{"one short", good[1:], false},
		{"one long", good + "a", false},
		{"padding", good[1:] + "=", false},
		{"plus", good[1:] + "+", false},
		{"slash", good[1:] + "/", false},
		{"space", good[1:] + " ", false},
		{"non ascii", good[2:] + "é", false},
		{"newline", good[1:] + "\n", false},
		{"percent escape", good[3:] + "%2e", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Valid(tt.token); got != tt.want {
				t.Errorf("Valid(%q) = %v, want %v", tt.token, got, tt.want)
			}
		})
	}
}
