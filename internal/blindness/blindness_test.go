// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package blindness

import (
	"reflect"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

type (
	plain struct {
		ID    int64
		Title string
		At    time.Time
		Tags  []string
	}
	fromStore struct{ W store.Wish }
	reserved  struct{ Reserved bool }
	jsonKey   struct {
		V bool `json:"taken"`
	}
	anyField   struct{ X any }
	bytesField struct{ B []byte }
	mapField   struct{ M map[string]string }
	setting    struct{ ReserveOpen bool }
)

func TestViolations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		typ     reflect.Type
		allowed map[string]bool
		want    bool
	}{
		{"plain fields", reflect.TypeFor[plain](), nil, false},
		{"store type", reflect.TypeFor[fromStore](), nil, true},
		{"reserved field", reflect.TypeFor[reserved](), nil, true},
		{"json key", reflect.TypeFor[jsonKey](), nil, true},
		{"any field", reflect.TypeFor[anyField](), nil, true},
		{"bytes field", reflect.TypeFor[bytesField](), nil, true},
		{"string map", reflect.TypeFor[mapField](), nil, true},
		{"setting not allowed", reflect.TypeFor[setting](), nil, true},
		{"setting allowed by name", reflect.TypeFor[setting](), map[string]bool{"blindness.setting.ReserveOpen": true}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := Violations(tc.typ, tc.allowed)
			if (len(got) > 0) != tc.want {
				t.Errorf("Violations(%s) = %v, want a violation: %v", tc.typ, got, tc.want)
			}
		})
	}
}
