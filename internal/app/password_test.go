// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/config"
)

const newPassword = "staple battery horse"

func (c *client) changePassword(body any) response {
	c.env.t.Helper()
	return c.post("/me/password", body)
}

func passwords(current, next string) map[string]any {
	return map[string]any{"current_password": current, "new_password": next}
}

// with adds one entry to a body.
func with(body map[string]any, key string, value any) map[string]any {
	body[key] = value
	return body
}

func requireChanged(t *testing.T, res response) {
	t.Helper()
	if res.Status != http.StatusNoContent || len(res.Body) != 0 {
		t.Fatalf("change password = %d %s, want 204 without a body", res.Status, res.Body)
	}
}

// signsIn reports whether the password signs the account of totpEmail in. The second factor is off.
func (e *env) signsIn(pw string) bool {
	e.t.Helper()
	res := e.login(e.client(), map[string]string{"email": totpEmail, "password": pw})
	return res.Status == http.StatusOK
}

func TestChangePassword(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	second := e.client()
	if res := e.login(second, loginBody()); res.Status != http.StatusOK {
		t.Fatalf("second login = %d %s", res.Status, res.Body)
	}
	other := e.client()
	other.signup("bob@example.com")
	token := c.createToken("reader", "read")

	requireChanged(t, c.changePassword(passwords(password, newPassword)))

	requireSignedIn(t, c)
	if res := second.get("/me"); res.Status != http.StatusUnauthorized {
		t.Errorf("the other session = %d, want 401", res.Status)
	}
	if res := e.rpc(token.Token, "tools/list", map[string]any{}); res.Status != http.StatusOK {
		t.Errorf("the API token = %d, want 200", res.Status)
	}
	if e.signsIn(password) {
		t.Error("the old password still signs in")
	}
	if !e.signsIn(newPassword) {
		t.Error("the new password does not sign in")
	}
	requireSignedIn(t, other)
	if res := e.login(e.client(), map[string]string{"email": "bob@example.com", "password": password}); res.Status != http.StatusOK {
		t.Errorf("login of the other owner = %d %s", res.Status, res.Body)
	}
}

func TestChangePasswordRefusals(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	second := e.client()
	if res := e.login(second, loginBody()); res.Status != http.StatusOK {
		t.Fatalf("second login = %d %s", res.Status, res.Body)
	}
	noCSRF := c.copy()
	noCSRF.noCSRF = true

	wantCode(t, e.client().changePassword(passwords(password, newPassword)), http.StatusUnauthorized, gen.Unauthenticated)
	wantCode(t, noCSRF.changePassword(passwords(password, newPassword)), http.StatusForbidden, gen.Forbidden)
	wantCode(t, c.changePassword(nil), http.StatusBadRequest, gen.ValidationFailed)
	wantCode(t, c.changePassword(passwords("not the password", newPassword)), http.StatusUnauthorized, gen.Unauthenticated)
	for name, tt := range map[string]struct {
		body  map[string]any
		field string
		want  gen.FieldErrorCode
	}{
		"no current password":    {map[string]any{"new_password": newPassword}, "current_password", gen.Required},
		"empty current password": {passwords("", newPassword), "current_password", gen.Required},
		"9 characters":           {passwords(password, strings.Repeat("ä", 9)), "new_password", gen.TooShort},
		"201 characters":         {passwords(password, strings.Repeat("ä", 201)), "new_password", gen.TooLong},
	} {
		code, field, fieldCode := fieldOf(t, c.changePassword(tt.body))
		if code != gen.ValidationFailed || field != tt.field || fieldCode != tt.want {
			t.Errorf("%s = %s %s %s, want %s %s", name, code, field, fieldCode, tt.field, tt.want)
		}
	}

	requireSignedIn(t, c)
	requireSignedIn(t, second)
	if !e.signsIn(password) {
		t.Error("the old password no longer signs in")
	}
}

func TestChangePasswordAtTheLengthLimits(t *testing.T) {
	t.Parallel()
	for name, next := range map[string]string{
		"10 characters":  strings.Repeat("ä", 10),
		"200 characters": strings.Repeat("€", 200),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			c := e.client()
			c.signup(totpEmail)
			requireChanged(t, c.changePassword(passwords(password, next)))
			if !e.signsIn(next) {
				t.Error("the new password does not sign in")
			}
		})
	}
}

func TestChangePasswordWithTheSecondFactor(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	acc := c.enableTotp()
	body := func() map[string]any { return passwords(password, newPassword) }

	wantCode(t, c.changePassword(body()), http.StatusUnauthorized, gen.TotpRequired)
	wantCode(t, c.changePassword(with(body(), "code", acc.wrongCode(e))), http.StatusUnauthorized, gen.TotpInvalid)
	both := with(with(body(), "code", acc.code(e)), "recovery_code", acc.codes[0])
	if code, field, _ := fieldOf(t, c.changePassword(both)); code != gen.ValidationFailed || field != "recovery_code" {
		t.Errorf("both codes = %s %s", code, field)
	}
	// A refused new password leaves the code usable.
	short := with(passwords(password, "too short"), "code", acc.code(e))
	wantCode(t, c.changePassword(short), http.StatusBadRequest, gen.ValidationFailed)
	requireChanged(t, c.changePassword(with(body(), "code", acc.code(e))))

	res := e.login(e.client(), loginBody("password", newPassword, "recovery_code", acc.codes[1]))
	if res.Status != http.StatusOK {
		t.Errorf("login with the new password = %d %s", res.Status, res.Body)
	}
}

func TestChangePasswordWithARecoveryCode(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	acc := c.enableTotp()

	requireChanged(t, c.changePassword(with(passwords(password, newPassword), "recovery_code", acc.codes[0])))

	spent := with(passwords(newPassword, password), "recovery_code", acc.codes[0])
	wantCode(t, c.changePassword(spent), http.StatusUnauthorized, gen.TotpInvalid)
}

func TestChangePasswordLocksAfterWrongCodes(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	acc := c.enableTotp()
	for range 5 {
		body := with(passwords(password, newPassword), "code", acc.wrongCode(e))
		wantCode(t, c.changePassword(body), http.StatusUnauthorized, gen.TotpInvalid)
	}
	body := with(passwords(password, newPassword), "code", acc.code(e))
	wantCode(t, c.changePassword(body), http.StatusTooManyRequests, gen.RateLimited)
}

func TestChangePasswordThroughTheProvider(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	requireLanding(t, providerSignIn(t, p, c, nil), origin+"/en-US/")

	wantCode(t, c.changePassword(passwords(password, newPassword)), http.StatusConflict, gen.Conflict)
	if n := e.count("SELECT count(*) FROM owners WHERE password_hash IS NULL"); n != 1 {
		t.Errorf("owners without a password = %d, want 1", n)
	}
}

func TestChangePasswordIsLimited(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config) { c.AuthAttempts = 3 })
	c := e.client()
	c.signup(totpEmail)
	for range 2 {
		wantCode(t, c.changePassword(passwords("not the password", newPassword)), http.StatusUnauthorized, gen.Unauthenticated)
	}
	wantCode(t, c.changePassword(passwords(password, newPassword)), http.StatusTooManyRequests, gen.RateLimited)
	wantCode(t, e.login(e.client(), loginBody()), http.StatusTooManyRequests, gen.RateLimited)
}

// A sign-in through the provider that takes the account over clears the password. A change that runs
// at the same time must not set one again. The test holds that clearing open in a transaction of its
// own until the change waits for it.
func TestChangePasswordDuringATakeover(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)

	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), "UPDATE owners SET password_hash = NULL"); err != nil {
		t.Fatal(err)
	}

	done := make(chan response, 1)
	go func() { done <- c.changePassword(passwords(password, newPassword)) }()
	deadline := time.Now().Add(10 * time.Second)
	for e.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the change never waited for the open transaction")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}

	wantCode(t, <-done, http.StatusUnauthorized, gen.Unauthenticated)
	if n := e.count("SELECT count(*) FROM owners WHERE password_hash IS NULL"); n != 1 {
		t.Errorf("owners without a password = %d, want 1", n)
	}
}
