// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"errors"
	"net/http"
	"regexp"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
)

// reset runs what the command reset-password runs.
func (e *env) reset(email string, removeSecondFactor bool) auth.PasswordReset {
	e.t.Helper()
	r, err := auth.ResetPassword(e.t.Context(), e.pool, email, removeSecondFactor, e.clock.Now())
	if err != nil {
		e.t.Fatalf("reset %s: %v", email, err)
	}
	return r
}

func TestResetPassword(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	list := c.createList("Birthday")
	second := e.client()
	if res := e.login(second, loginBody()); res.Status != http.StatusOK {
		t.Fatalf("second login = %d %s", res.Status, res.Body)
	}
	token := c.createToken("reader", "read")
	other := e.client()
	other.signup("bob@example.com")
	otherToken := other.createToken("reader", "read")

	r := e.reset(totpEmail, false)

	if !regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]{5}(-[0-9a-hjkmnp-tv-z]{5}){3}$`).MatchString(r.Password) {
		t.Errorf("password %q has the wrong form", r.Password)
	}
	if want := (auth.PasswordReset{Email: totpEmail, Password: r.Password, HadPassword: true}); r != want {
		t.Errorf("reset = %+v, want %+v", r, want)
	}
	for name, session := range map[string]*client{"first": c, "second": second} {
		if res := session.get("/me"); res.Status != http.StatusUnauthorized {
			t.Errorf("the %s session = %d, want 401", name, res.Status)
		}
	}
	if res := e.rpc(token.Token, "tools/list", map[string]any{}); res.Status != http.StatusUnauthorized {
		t.Errorf("the API token = %d, want 401", res.Status)
	}
	if e.signsIn(password) {
		t.Error("the old password still signs in")
	}
	again := e.client()
	if res := e.login(again, loginBody("password", r.Password)); res.Status != http.StatusOK {
		t.Fatalf("login with the new password = %d %s", res.Status, res.Body)
	}
	if res := again.get("/lists/" + list.Id.String()); res.Status != http.StatusOK {
		t.Errorf("the list = %d, want 200", res.Status)
	}

	requireSignedIn(t, other)
	if res := e.rpc(otherToken.Token, "tools/list", map[string]any{}); res.Status != http.StatusOK {
		t.Errorf("the token of the other owner = %d, want 200", res.Status)
	}
	if res := e.login(e.client(), map[string]string{"email": "bob@example.com", "password": password}); res.Status != http.StatusOK {
		t.Errorf("login of the other owner = %d %s", res.Status, res.Body)
	}
}

func TestResetPasswordFindsTheAddress(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.client().signup(totpEmail)

	r := e.reset("  ADA@Example.COM ", false)

	if r.Email != totpEmail || !e.signsIn(r.Password) {
		t.Errorf("reset of %q does not sign in", r.Email)
	}
}

func TestResetPasswordOfAnUnknownAddress(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)

	_, err := auth.ResetPassword(t.Context(), e.pool, "bob@example.com", true, e.clock.Now())

	if !errors.Is(err, auth.ErrUnknownOwner) {
		t.Errorf("error = %v, want ErrUnknownOwner", err)
	}
	requireSignedIn(t, c)
	if !e.signsIn(password) {
		t.Error("the password no longer signs in")
	}
}

func TestResetPasswordKeepsTheSecondFactor(t *testing.T) {
	t.Parallel()
	for name, factor := range map[string]func(*env, totpAccount) (string, string){
		"a code":          func(e *env, a totpAccount) (string, string) { return "code", a.code(e) },
		"a recovery code": func(_ *env, a totpAccount) (string, string) { return "recovery_code", a.codes[0] },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			c := e.client()
			c.signup(totpEmail)
			acc := c.enableTotp()

			r := e.reset(totpEmail, false)

			if !r.SecondFactorOn || r.SecondFactorRemoved {
				t.Errorf("reset = %+v, want the second factor on", r)
			}
			wantCode(t, e.login(e.client(), loginBody("password", r.Password)), http.StatusUnauthorized, gen.TotpRequired)
			field, value := factor(e, acc)
			if res := e.login(e.client(), loginBody("password", r.Password, field, value)); res.Status != http.StatusOK {
				t.Errorf("login = %d %s", res.Status, res.Body)
			}
		})
	}
}

func TestResetPasswordRemovesTheSecondFactor(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	owner := c.signup(totpEmail)
	acc := c.enableTotp()
	for range 5 {
		wantCode(t, e.login(e.client(), loginBody("code", acc.wrongCode(e))), http.StatusUnauthorized, gen.TotpInvalid)
	}
	wantCode(t, e.login(e.client(), loginBody("code", acc.code(e))), http.StatusTooManyRequests, gen.RateLimited)

	r := e.reset(totpEmail, true)

	if r.SecondFactorOn || !r.SecondFactorRemoved {
		t.Errorf("reset = %+v, want the second factor removed", r)
	}
	for _, table := range []string{"owner_totp", "owner_recovery_codes"} {
		if n := e.count("SELECT count(*) FROM "+table+" WHERE owner_id = $1", owner.Id); n != 0 {
			t.Errorf("%s = %d rows, want 0", table, n)
		}
	}
	again := e.client()
	if res := e.login(again, loginBody("password", r.Password)); res.Status != http.StatusOK {
		t.Fatalf("login without a code = %d %s", res.Status, res.Body)
	}
	again.enableTotp()
}

func TestResetPasswordOfAnAccountFromTheProvider(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	requireLanding(t, providerSignIn(t, p, c, nil), origin+"/en-US/")
	before := requireSignedIn(t, c)

	r := e.reset(totpEmail, false)

	if r.HadPassword {
		t.Error("HadPassword = true, want false")
	}
	again := e.client()
	if res := e.login(again, loginBody("password", r.Password)); res.Status != http.StatusOK {
		t.Fatalf("login with the new password = %d %s", res.Status, res.Body)
	}
	if me := requireSignedIn(t, again); me.Id != before.Id || !me.HasPassword {
		t.Errorf("me = %+v, want the same account with a password", me)
	}
	throughProvider := e.client()
	requireLanding(t, providerSignIn(t, p, throughProvider, nil), origin+"/en-US/")
	if me := requireSignedIn(t, throughProvider); me.Id != before.Id {
		t.Errorf("the provider reaches %s, want %s", me.Id, before.Id)
	}
}

func TestResetPasswordTwice(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.client().signup(totpEmail)

	first := e.reset(totpEmail, false)
	second := e.reset(totpEmail, false)

	if first.Password == second.Password {
		t.Fatal("two resets gave the same password")
	}
	if e.signsIn(first.Password) {
		t.Error("the first password still signs in")
	}
	if !e.signsIn(second.Password) {
		t.Error("the second password does not sign in")
	}
}
