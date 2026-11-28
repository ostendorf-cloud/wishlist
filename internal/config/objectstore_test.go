// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// The keys are obvious fakes. Tests search for them in output to prove they
// never leak.
const (
	dummyAccessKey = "dummy-access-key-not-real"
	dummySecretKey = "dummy-secret-key-not-real"
)

func storeEnv() map[string]string {
	return with(validEnv(), map[string]string{
		"OBJECT_STORE_ENDPOINT":   "http://s3.example.invalid:8333",
		"OBJECT_STORE_REGION":     "ac1",
		"OBJECT_STORE_BUCKET":     "wishlist",
		"OBJECT_STORE_ACCESS_KEY": dummyAccessKey,
		"OBJECT_STORE_SECRET_KEY": dummySecretKey,
	})
}

func TestObjectStoreIsOffByDefault(t *testing.T) {
	t.Parallel()

	cfg, err := Load(env(validEnv()))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ObjectStore.Enabled() {
		t.Errorf("ObjectStore = %v, want it off without any OBJECT_STORE_ variable", cfg.ObjectStore)
	}
}

// docker compose passes every unset variable of its .env as an empty one.
func TestObjectStoreIsOffWhenEveryVariableIsEmpty(t *testing.T) {
	t.Parallel()

	cfg, err := Load(env(with(validEnv(), map[string]string{
		"OBJECT_STORE_ENDPOINT":   "",
		"OBJECT_STORE_REGION":     "",
		"OBJECT_STORE_BUCKET":     "",
		"OBJECT_STORE_ACCESS_KEY": "",
		"OBJECT_STORE_SECRET_KEY": "",
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ObjectStore.Enabled() {
		t.Errorf("ObjectStore = %v, want it off with empty variables", cfg.ObjectStore)
	}
}

func TestObjectStoreIsReadWhenComplete(t *testing.T) {
	t.Parallel()

	cfg, err := Load(env(storeEnv()))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := ObjectStore{
		Endpoint: "http://s3.example.invalid:8333", Region: "ac1", Bucket: "wishlist",
		AccessKey: dummyAccessKey, SecretKey: dummySecretKey,
	}
	if cfg.ObjectStore != want || !cfg.ObjectStore.Enabled() {
		t.Errorf("ObjectStore = %#v, want %#v", cfg.ObjectStore, want)
	}
}

func TestObjectStoreNeedsTheWholeSet(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"OBJECT_STORE_ENDPOINT", "OBJECT_STORE_REGION", "OBJECT_STORE_BUCKET",
		"OBJECT_STORE_ACCESS_KEY", "OBJECT_STORE_SECRET_KEY",
	} {
		t.Run("without "+name, func(t *testing.T) {
			t.Parallel()

			_, err := Load(env(with(storeEnv(), map[string]string{name: ""})))
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("Load() error = %v, want one naming %s", err, name)
			}
		})
	}

	t.Run("one variable alone", func(t *testing.T) {
		t.Parallel()

		_, err := Load(env(with(validEnv(), map[string]string{"OBJECT_STORE_BUCKET": "wishlist"})))
		if err == nil || !strings.Contains(err.Error(), "OBJECT_STORE_ENDPOINT") {
			t.Fatalf("Load() error = %v, want one naming OBJECT_STORE_ENDPOINT", err)
		}
	})

	t.Run("every missing variable in one error", func(t *testing.T) {
		t.Parallel()

		_, err := Load(env(with(validEnv(), map[string]string{"OBJECT_STORE_BUCKET": "wishlist"})))
		if err == nil {
			t.Fatal("Load() error = nil")
		}
		for _, name := range []string{"OBJECT_STORE_ENDPOINT", "OBJECT_STORE_REGION", "OBJECT_STORE_ACCESS_KEY", "OBJECT_STORE_SECRET_KEY"} {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("error = %v, want it to name %s", err, name)
			}
		}
	})
}

func TestObjectStoreRefusesASettingThatCannotWork(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		changes map[string]string
	}{
		{"endpoint without a scheme", map[string]string{"OBJECT_STORE_ENDPOINT": "s3.example.invalid:8333"}},
		{"endpoint with credentials", map[string]string{"OBJECT_STORE_ENDPOINT": "http://" + dummyAccessKey + ":" + dummySecretKey + "@s3.example.invalid"}},
		{"bucket with a slash", map[string]string{"OBJECT_STORE_BUCKET": "a/b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := Load(env(with(storeEnv(), tt.changes)))
			if err == nil || !strings.Contains(err.Error(), "OBJECT_STORE") {
				t.Fatalf("Load() error = %v, want one about the object store", err)
			}
			for _, secret := range []string{dummyAccessKey, dummySecretKey} {
				if strings.Contains(err.Error(), secret) {
					t.Errorf("the error repeats a key: %v", err)
				}
			}
		})
	}
}

func TestObjectStoreKeysHaveAFileTwin(t *testing.T) {
	t.Parallel()

	keys := []struct {
		name string
		get  func(ObjectStore) string
	}{
		{"OBJECT_STORE_ACCESS_KEY", func(o ObjectStore) string { return o.AccessKey }},
		{"OBJECT_STORE_SECRET_KEY", func(o ObjectStore) string { return o.SecretKey }},
	}
	for _, key := range keys {
		t.Run(key.name+" from file", func(t *testing.T) {
			t.Parallel()

			path := writeFile(t, "  from-a-file\n")
			cfg, err := Load(env(with(storeEnv(), map[string]string{key.name: "", key.name + "_FILE": path})))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if got := key.get(cfg.ObjectStore); got != "from-a-file" {
				t.Errorf("value = %q, want the trimmed file content", got)
			}
		})

		t.Run(key.name+" direct and file", func(t *testing.T) {
			t.Parallel()

			path := writeFile(t, "x")
			_, err := Load(env(with(storeEnv(), map[string]string{key.name + "_FILE": path})))
			if err == nil || !strings.Contains(err.Error(), key.name+"_FILE") {
				t.Errorf("error = %v, want one naming %s_FILE for setting both", err, key.name)
			}
		})

		t.Run(key.name+" empty file", func(t *testing.T) {
			t.Parallel()

			path := writeFile(t, "\n")
			_, err := Load(env(with(storeEnv(), map[string]string{key.name: "", key.name + "_FILE": path})))
			if err == nil || !strings.Contains(err.Error(), "empty") {
				t.Errorf("error = %v, want one about an empty file", err)
			}
		})
	}
}

func TestObjectStoreNeverPrintsItsKeys(t *testing.T) {
	t.Parallel()

	cfg, err := Load(env(storeEnv()))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	leaks := func(s string) bool {
		return strings.Contains(s, dummyAccessKey) || strings.Contains(s, dummySecretKey)
	}

	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		if out := fmt.Sprintf(verb, cfg.ObjectStore); leaks(out) {
			t.Errorf("Sprintf(%q) leaks a key: %s", verb, out)
		}
		if out := fmt.Sprintf(verb, cfg); leaks(out) {
			t.Errorf("Sprintf(%q) of the whole Config leaks a key: %s", verb, out)
		}
	}

	for _, v := range []any{cfg.ObjectStore, cfg} {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if leaks(string(raw)) {
			t.Errorf("JSON leaks a key: %s", raw)
		}
	}

	var out strings.Builder
	logger := slog.New(slog.NewJSONHandler(&out, nil))
	logger.Info("config", "object_store", cfg.ObjectStore, "all", cfg)
	logger.Info("config", slog.Any("store", cfg.ObjectStore))
	if leaks(out.String()) {
		t.Errorf("the log leaks a key: %s", out.String())
	}
}
