// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package blindness is the reflection walk behind the response half of the
// blindness guarantee (docs/adr/0001-blind-reservations.md).
//
// The owner API and the MCP server both send typed values to a person whose
// own wishes they show, and neither may ever carry what a guest did. Each
// package's tests call Violations on every response type it can send. The walk
// follows struct fields (embedded ones too), pointers, slices, arrays and
// maps, and reports:
//
//   - any named type of internal/store, which also covers Reservation,
//     GuestWish and GuestList and anything later added to guest.go,
//   - a type or field named like a reservation, in Go or in its JSON tag,
//   - an interface, function or channel, where the walk cannot see what goes
//     out (an any field is itself a violation),
//   - a type with its own JSON or text encoding, which hides its fields,
//   - a free form field: a byte slice or a map of string to string.
//
// Production code never imports this package: only tests do.
package blindness

import (
	"encoding"
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// storePath is the import path of the store, whose types never go out.
const storePath = "github.com/ostendorf-cloud/wishlist/internal/store"

// blindName matches a name that speaks of what guests did. The name check is a
// heuristic: a clever name gets past it. The typed walk (no store type, no
// interface, no opaque encoding, no free form bytes or string map) is the
// real guard, and review of every new response field is the last one.
var blindName = regexp.MustCompile(
	`(?i)reserv|guest|taken|bought|pledge|claim|purchas|book|contrib|donor|donat|giver|gift_?by|amount_?cents`)

var (
	jsonMarshaler = reflect.TypeFor[json.Marshaler]()
	textMarshaler = reflect.TypeFor[encoding.TextMarshaler]()
	timeType      = reflect.TypeFor[time.Time]()
)

// Violations returns what makes root unsafe for a response to an owner, one
// line each, or nothing. allowed names the fields that match the name check
// and are harmless, as "<package>.<Type>.<Field>". Keep such a list short and
// reviewed.
func Violations(root reflect.Type, allowed map[string]bool) []string {
	w := &walker{seen: map[reflect.Type]bool{}, allowed: allowed}
	w.walk(root, root.String())
	return w.found
}

type walker struct {
	seen    map[reflect.Type]bool
	allowed map[string]bool
	found   []string
}

func (w *walker) add(path, why string) { w.found = append(w.found, path+": "+why) }

func (w *walker) walk(t reflect.Type, path string) {
	if t == timeType || w.seen[t] {
		return
	}
	w.seen[t] = true

	if t.Name() != "" {
		if strings.HasPrefix(t.PkgPath(), storePath) {
			w.add(path, "type of internal/store: "+t.String())
			return
		}
		if blindName.MatchString(t.Name()) {
			w.add(path, "type named like a reservation: "+t.String())
		}
	}
	if t.Implements(jsonMarshaler) || reflect.PointerTo(t).Implements(jsonMarshaler) ||
		t.Implements(textMarshaler) || reflect.PointerTo(t).Implements(textMarshaler) {
		w.add(path, "own encoding hides the fields: "+t.String())
		return
	}

	switch t.Kind() {
	case reflect.Struct:
		for f := range t.Fields() {
			if !f.IsExported() && !f.Anonymous {
				continue
			}
			jsonName, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if jsonName == "-" {
				continue
			}
			key := shortPkg(t) + "." + t.Name() + "." + f.Name
			if !w.allowed[key] && (blindName.MatchString(f.Name) || blindName.MatchString(jsonName)) {
				w.add(path+"."+f.Name, "field named like a reservation")
			}
			// Free form content cannot be walked: a byte slice or a string
			// map can carry anything. Allow one only by name, reviewed.
			if !w.allowed[key] && freeForm(f.Type) {
				w.add(path+"."+f.Name, "free form field ([]byte or map[string]string)")
			}
			w.walk(f.Type, path+"."+f.Name)
		}
	case reflect.Pointer, reflect.Slice, reflect.Array:
		w.walk(t.Elem(), path+"[]")
	case reflect.Map:
		w.walk(t.Key(), path+"[key]")
		w.walk(t.Elem(), path+"[value]")
	case reflect.Interface:
		w.add(path, "interface: the walk cannot see what goes out")
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		w.add(path, "kind "+t.Kind().String()+" cannot be checked")
	default:
		// Basic kinds carry no structure.
	}
}

func freeForm(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Slice:
		return t.Elem().Kind() == reflect.Uint8
	case reflect.Map:
		return t.Key().Kind() == reflect.String && t.Elem().Kind() == reflect.String
	default:
		return false
	}
}

func shortPkg(t reflect.Type) string {
	p := t.PkgPath()
	return p[strings.LastIndex(p, "/")+1:]
}
