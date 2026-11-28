// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

const dummyOIDCSecret = "oidc-secret-not-real"

func TestOIDCIsOffByDefault(t *testing.T) {
	t.Parallel()
	cfg, err := Load(env(validEnv()))
	if err != nil || cfg.OIDC.Enabled() {
		t.Fatalf("default: enabled = %v, err %v, want off", cfg.OIDC.Enabled(), err)
	}
}

func TestOIDCNeedsAllThreeSettingsOrNone(t *testing.T) {
	t.Parallel()
	all := map[string]string{
		"OIDC_ISSUER":        "https://idp.example.invalid",
		"OIDC_CLIENT_ID":     "wishlist",
		"OIDC_CLIENT_SECRET": dummyOIDCSecret,
	}
	cfg, err := Load(env(with(validEnv(), all)))
	if err != nil || !cfg.OIDC.Enabled() || cfg.OIDC.ClientSecret != dummyOIDCSecret {
		t.Fatalf("all three: %+v, err %v, want it enabled", cfg.OIDC, err)
	}
	for _, missing := range []string{"OIDC_ISSUER", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET"} {
		t.Run("without "+missing, func(t *testing.T) {
			t.Parallel()
			_, err := Load(env(with(validEnv(), with(all, map[string]string{missing: ""}))))
			if err == nil || !strings.Contains(err.Error(), missing) {
				t.Errorf("Load() error = %v, want one naming %s", err, missing)
			}
		})
	}
}

func TestTheOIDCSecretComesFromAFileToo(t *testing.T) {
	t.Parallel()
	path := writeFile(t, dummyOIDCSecret+"\n")
	cfg, err := Load(env(with(validEnv(), map[string]string{
		"OIDC_ISSUER":             "https://idp.example.invalid",
		"OIDC_CLIENT_ID":          "wishlist",
		"OIDC_CLIENT_SECRET_FILE": path,
	})))
	if err != nil || cfg.OIDC.ClientSecret != dummyOIDCSecret {
		t.Fatalf("file: err %v, secret matches = %v", err, cfg.OIDC.ClientSecret == dummyOIDCSecret)
	}
}

func TestTheOIDCSecretNeverReachesFmt(t *testing.T) {
	t.Parallel()
	o := OIDC{Issuer: "https://idp.example.invalid", ClientID: "wishlist", ClientSecret: dummyOIDCSecret}
	cfg, err := Load(env(with(validEnv(), map[string]string{
		"OIDC_ISSUER":        o.Issuer,
		"OIDC_CLIENT_ID":     o.ClientID,
		"OIDC_CLIENT_SECRET": dummyOIDCSecret,
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
		for what, value := range map[string]any{"oidc": o, "oidc pointer": &o, "config": cfg, "config pointer": &cfg} {
			if out := fmt.Sprintf(verb, value); strings.Contains(out, dummyOIDCSecret) {
				t.Errorf("Sprintf(%q) of the %s leaks the client secret: %s", verb, what, out)
			}
		}
	}
	if out := fmt.Sprintf("%v", o); !strings.Contains(out, o.Issuer) || !strings.Contains(out, o.ClientID) {
		t.Errorf("Sprintf(%%v) = %q, want the issuer and the client id", out)
	}
}

func TestTheOIDCSecretNeverReachesALogOrJSON(t *testing.T) {
	t.Parallel()
	o := OIDC{Issuer: "https://idp.example.invalid", ClientID: "wishlist", ClientSecret: dummyOIDCSecret}
	raw, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	slog.New(slog.NewJSONHandler(&logged, nil)).LogAttrs(context.Background(), slog.LevelInfo, "config", slog.Any("oidc", o))
	for name, out := range map[string]string{"json": string(raw), "log": logged.String()} {
		if strings.Contains(out, dummyOIDCSecret) {
			t.Errorf("the %s output holds the client secret", name)
		}
	}
}
