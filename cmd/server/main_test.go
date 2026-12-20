// SPDX-License-Identifier: Apache-2.0

package main

import "testing"

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no argument", nil, 2},
		{"two arguments", []string{"serve", "now"}, 2},
		{"an unknown command", []string{"explode"}, 2},
		{"version", []string{"version"}, 0},
		{"the version flag", []string{"--version"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := run(tt.args); got != tt.want {
				t.Errorf("run(%v) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}

func TestVersionLine(t *testing.T) {
	if got, want := versionLine(), "wishlist dev (unknown)"; got != want {
		t.Errorf("versionLine() = %q, want %q", got, want)
	}
}

func TestServeNeedsASetting(t *testing.T) {
	t.Setenv("WISHLIST_DATABASE_URL", "")
	if got := run([]string{"migrate"}); got != 1 {
		t.Errorf("migrate without a database url = %d, want 1", got)
	}
}
