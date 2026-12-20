// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"encoding/base32"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
)

const totpEmail = "ada@example.com"

// totpAccount is an owner with the second factor on, and the secret of the authenticator app.
type totpAccount struct {
	secret []byte
	codes  []string
}

// code is the code the app shows now.
func (a totpAccount) code(e *env) string { return auth.CodeAt(a.secret, auth.Step(e.clock.Now())) }

// wrongCode is a code that no step near now accepts.
func (a totpAccount) wrongCode(e *env) string {
	for i := range 1_000_000 {
		code := []byte("000000")
		for j, n := 5, i; j >= 0; j, n = j-1, n/10 {
			code[j] = byte('0' + n%10)
		}
		if _, ok := auth.MatchStep(a.secret, string(code), e.clock.Now()); !ok {
			return string(code)
		}
	}
	panic("every code matches")
}

// startSetup calls the setup and returns the secret of the app.
func (c *client) startSetup() []byte {
	c.env.t.Helper()
	res := c.post("/me/totp/setup", nil)
	if res.Status != http.StatusOK {
		c.env.t.Fatalf("setup = %d %s", res.Status, res.Body)
	}
	var setup gen.TotpSetup
	res.decode(c.env.t, &setup)
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(setup.Secret)
	if err != nil || len(secret) != 20 {
		c.env.t.Fatalf("secret %q: %v", setup.Secret, err)
	}
	if want := auth.ProvisioningURI("wishlist", totpEmail, secret); setup.Uri != want {
		c.env.t.Fatalf("uri = %s, want %s", setup.Uri, want)
	}
	return secret
}

// enableTotp turns the second factor on for the owner of the client, then moves the clock on by one
// step, so the code that confirmed it is no longer the current one.
func (c *client) enableTotp() totpAccount {
	c.env.t.Helper()
	acc := totpAccount{secret: c.startSetup()}
	res := c.post("/me/totp/confirm", map[string]string{"code": acc.code(c.env)})
	if res.Status != http.StatusOK {
		c.env.t.Fatalf("confirm = %d %s", res.Status, res.Body)
	}
	var codes gen.RecoveryCodes
	res.decode(c.env.t, &codes)
	acc.codes = codes.Codes
	c.env.clock.Advance(auth.TOTPPeriod)
	return acc
}

func (e *env) login(c *client, body map[string]string) response {
	e.t.Helper()
	return c.post("/auth/login", body)
}

func loginBody(extra ...string) map[string]string {
	body := map[string]string{"email": totpEmail, "password": password}
	for i := 0; i+1 < len(extra); i += 2 {
		body[extra[i]] = extra[i+1]
	}
	return body
}

func (e *env) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(e.t.Context(), query, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestTOTPSetupAndConfirm(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	first := e.client()
	owner := first.signup(totpEmail)
	if owner.TotpEnabled {
		t.Error("a new owner has the second factor on")
	}
	other := e.client()
	if res := e.login(other, loginBody()); res.Status != http.StatusOK {
		t.Fatalf("second login = %d %s", res.Status, res.Body)
	}

	secret := first.startSetup()
	acc := totpAccount{secret: secret}
	var me gen.Owner
	first.get("/me").decode(t, &me)
	if me.TotpEnabled {
		t.Error("a pending setup turns the second factor on")
	}
	if res := e.login(e.client(), loginBody()); res.Status != http.StatusOK {
		t.Errorf("login with a pending setup = %d %s", res.Status, res.Body)
	}
	if res := first.post("/me/totp/confirm", map[string]string{"code": acc.wrongCode(e)}); res.Status != http.StatusUnauthorized || res.code(t) != gen.TotpInvalid {
		t.Errorf("confirm with a wrong code = %d %s", res.Status, res.Body)
	}
	if res := first.get("/me"); res.Status != http.StatusOK {
		t.Fatal("the session ended")
	}

	// A new setup replaces the pending one, and the old secret no longer confirms.
	replaced := first.startSetup()
	if bytes.Equal(replaced, secret) {
		t.Fatal("the new setup kept the secret")
	}
	if res := first.post("/me/totp/confirm", map[string]string{"code": acc.code(e)}); res.Status != http.StatusUnauthorized {
		t.Errorf("confirm with the code of the replaced secret = %d %s", res.Status, res.Body)
	}
	acc.secret = replaced
	res := first.post("/me/totp/confirm", map[string]string{"code": " " + acc.code(e)[:3] + " " + acc.code(e)[3:]})
	if res.Status != http.StatusOK {
		t.Fatalf("confirm = %d %s", res.Status, res.Body)
	}
	var codes gen.RecoveryCodes
	res.decode(t, &codes)
	if len(codes.Codes) != 10 {
		t.Errorf("recovery codes = %d, want 10", len(codes.Codes))
	}

	first.get("/me").decode(t, &me)
	if !me.TotpEnabled {
		t.Error("/me does not show the second factor")
	}
	if res := other.get("/me"); res.Status != http.StatusUnauthorized {
		t.Errorf("the other session = %d, want it ended", res.Status)
	}

	if res := first.post("/me/totp/setup", nil); res.Status != http.StatusConflict || res.code(t) != gen.TotpEnabled {
		t.Errorf("setup while on = %d %s", res.Status, res.Body)
	} else if contains(res.Body, EncodeForTest(replaced)) {
		t.Error("the answer holds the secret")
	}
	if res := first.post("/me/totp/confirm", map[string]string{"code": acc.code(e)}); res.Status != http.StatusConflict || res.code(t) != gen.TotpNotPending {
		t.Errorf("confirm while on = %d %s", res.Status, res.Body)
	}
	if res := first.get("/me"); contains(res.Body, EncodeForTest(replaced), "secret") {
		t.Errorf("/me holds the secret: %s", res.Body)
	}

	// The code that confirmed the second factor is spent.
	if res := e.login(e.client(), loginBody("code", acc.code(e))); res.Status != http.StatusUnauthorized || res.code(t) != gen.TotpInvalid {
		t.Errorf("login with the code of the confirmation = %d %s", res.Status, res.Body)
	}
}

// EncodeForTest is the base32 form of a secret, as the setup shows it.
func EncodeForTest(secret []byte) string { return auth.EncodeSecret(secret) }

func TestTOTPConfirmWithoutSetup(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	if res := c.post("/me/totp/confirm", map[string]string{"code": "123456"}); res.Status != http.StatusConflict || res.code(t) != gen.TotpNotPending {
		t.Errorf("confirm without a setup = %d %s", res.Status, res.Body)
	}
	if res := c.post("/me/totp/confirm", nil); res.Status != http.StatusBadRequest {
		t.Errorf("confirm without a body = %d %s", res.Status, res.Body)
	}
}

func TestTOTPLogin(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	acc := c.enableTotp()

	tests := []struct {
		name     string
		body     map[string]string
		wantCode gen.ErrorCode
	}{
		{"no code", loginBody(), gen.TotpRequired},
		{"wrong password without a code", map[string]string{"email": totpEmail, "password": "not the password"}, gen.Unauthenticated},
		{"wrong password with a code", map[string]string{"email": totpEmail, "password": "not the password", "code": acc.code(e)}, gen.Unauthenticated},
		{"unknown email", map[string]string{"email": "nobody@example.com", "password": password}, gen.Unauthenticated},
		{"both a code and a recovery code", loginBody("code", acc.code(e), "recovery_code", acc.codes[0]), gen.ValidationFailed},
		{"a wrong code", loginBody("code", acc.wrongCode(e)), gen.TotpInvalid},
		{"letters", loginBody("code", "abcdef"), gen.TotpInvalid},
		{"a wrong recovery code", loginBody("recovery_code", "00000-00000"), gen.TotpInvalid},
	}
	unknown := e.login(e.client(), map[string]string{"email": "nobody@example.com", "password": password})
	for _, tt := range tests {
		res := e.login(e.client(), tt.body)
		if res.code(t) != tt.wantCode {
			t.Errorf("%s: %d %s, want %s", tt.name, res.Status, res.Body, tt.wantCode)
		}
		// A wrong password answers like an unknown address, with or without a code.
		if tt.wantCode == gen.Unauthenticated && !bytes.Equal(res.Body, unknown.Body) {
			t.Errorf("%s: the answer differs from the one for an unknown address: %s", tt.name, res.Body)
		}
	}

	// The wrong codes above count as failures, which a right code resets.
	good := e.client()
	res := e.login(good, loginBody("code", acc.code(e)))
	if res.Status != http.StatusOK {
		t.Fatalf("login with a code = %d %s", res.Status, res.Body)
	}
	var owner gen.Owner
	res.decode(t, &owner)
	if !owner.TotpEnabled {
		t.Error("login does not show the second factor")
	}
	if r := good.get("/me"); r.Status != http.StatusOK {
		t.Errorf("me = %d", r.Status)
	}

	// The same code again is a replay.
	if res := e.login(e.client(), loginBody("code", acc.code(e))); res.Status != http.StatusUnauthorized || res.code(t) != gen.TotpInvalid {
		t.Errorf("replay = %d %s", res.Status, res.Body)
	}
	// An earlier step is a replay as well, although the window still holds it.
	e.clock.Advance(auth.TOTPPeriod)
	if res := e.login(e.client(), loginBody("code", acc.code(e))); res.Status != http.StatusOK {
		t.Errorf("the next code = %d %s", res.Status, res.Body)
	}
	earlier := auth.CodeAt(acc.secret, auth.Step(e.clock.Now())-1)
	if res := e.login(e.client(), loginBody("code", earlier)); res.Status != http.StatusUnauthorized {
		t.Errorf("a code of an earlier step = %d %s", res.Status, res.Body)
	}
}

func TestTOTPParallelLoginsUseACodeOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	acc := c.enableTotp()
	code := acc.code(e)

	const n = 8
	statuses := make([]int, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i] = e.login(e.client(), loginBody("code", code)).Status
		}()
	}
	wg.Wait()
	ok := 0
	for _, s := range statuses {
		if s == http.StatusOK {
			ok++
		}
	}
	if ok != 1 {
		t.Errorf("statuses = %v, want exactly one 200", statuses)
	}
}

func TestTOTPLockout(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	owner := c.signup(totpEmail)
	acc := c.enableTotp()

	for i := range 5 {
		if res := e.login(e.client(), loginBody("code", acc.wrongCode(e))); res.Status != http.StatusUnauthorized || res.code(t) != gen.TotpInvalid {
			t.Fatalf("wrong code %d = %d %s", i+1, res.Status, res.Body)
		}
	}
	res := e.login(e.client(), loginBody("code", acc.code(e)))
	if res.Status != http.StatusTooManyRequests || res.code(t) != gen.RateLimited {
		t.Fatalf("a right code while locked = %d %s", res.Status, res.Body)
	}
	if got := res.Header.Get("Retry-After"); got != "901" {
		t.Errorf("Retry-After = %q, want 901", got)
	}
	// A recovery code does not get around the lock either, and it stays unspent.
	if res := e.login(e.client(), loginBody("recovery_code", acc.codes[0])); res.Status != http.StatusTooManyRequests {
		t.Errorf("a recovery code while locked = %d %s", res.Status, res.Body)
	}
	e.clock.Advance(15*time.Minute + time.Second)
	if res := e.login(e.client(), loginBody("code", acc.code(e))); res.Status != http.StatusOK {
		t.Fatalf("a right code after the lock = %d %s", res.Status, res.Body)
	}
	if n := e.count(`SELECT failed_attempts FROM owner_totp WHERE owner_id = $1`, owner.Id); n != 0 {
		t.Errorf("failed attempts = %d after a right code, want 0", n)
	}
	if n := e.count(`SELECT count(*) FROM owner_recovery_codes WHERE owner_id = $1 AND used_at IS NULL`, owner.Id); n != 10 {
		t.Errorf("unused recovery codes = %d, want 10", n)
	}
}

func TestTOTPConfirmCountsAgainstTheLockout(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	acc := totpAccount{secret: c.startSetup()}
	for range 5 {
		c.post("/me/totp/confirm", map[string]string{"code": acc.wrongCode(e)})
	}
	if res := c.post("/me/totp/confirm", map[string]string{"code": acc.code(e)}); res.Status != http.StatusTooManyRequests {
		t.Errorf("confirm while locked = %d %s", res.Status, res.Body)
	}
}

func TestTOTPRecoveryCodes(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	owner := c.signup(totpEmail)
	acc := c.enableTotp()

	// How a person types it does not matter.
	typed := strings.ToUpper(strings.ReplaceAll(acc.codes[0], "-", " "))
	res := e.login(e.client(), loginBody("recovery_code", typed))
	if res.Status != http.StatusOK {
		t.Fatalf("login with a recovery code = %d %s", res.Status, res.Body)
	}
	if res := e.login(e.client(), loginBody("recovery_code", acc.codes[0])); res.Status != http.StatusUnauthorized || res.code(t) != gen.TotpInvalid {
		t.Errorf("a recovery code twice = %d %s", res.Status, res.Body)
	}
	if res := e.login(e.client(), loginBody("recovery_code", acc.codes[1])); res.Status != http.StatusOK {
		t.Errorf("another recovery code = %d %s", res.Status, res.Body)
	}
	if res := e.login(e.client(), loginBody("recovery_code", strings.Repeat("a", 40))); res.Status != http.StatusUnauthorized {
		t.Errorf("a long recovery code = %d %s", res.Status, res.Body)
	}

	// Only hashes are stored.
	if n := e.count(`SELECT count(*) FROM owner_recovery_codes WHERE owner_id = $1`, owner.Id); n != 10 {
		t.Errorf("stored codes = %d, want 10", n)
	}
	for _, code := range acc.codes {
		if n := e.count(`SELECT count(*) FROM owner_recovery_codes WHERE code_hash = $1`, auth.HashRecoveryCode(code)); n != 1 {
			t.Errorf("rows with the hash of %q = %d, want 1", code, n)
		}
		plain := strings.ReplaceAll(code, "-", "")
		if n := e.count(`SELECT count(*) FROM owner_recovery_codes WHERE position($1::bytea in code_hash) > 0 OR position($2::bytea in code_hash) > 0`, []byte(code), []byte(plain)); n != 0 {
			t.Errorf("a row holds %q in the clear", code)
		}
	}
	if n := e.count(`SELECT count(*) FROM owner_recovery_codes WHERE owner_id = $1 AND used_at IS NOT NULL`, owner.Id); n != 2 {
		t.Errorf("used codes = %d, want 2", n)
	}
}

func TestTOTPDisable(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	owner := c.signup(totpEmail)
	if res := c.post("/me/totp/disable", map[string]string{"password": password, "code": "123456"}); res.Status != http.StatusConflict {
		t.Errorf("disable while off = %d %s", res.Status, res.Body)
	}
	acc := c.enableTotp()

	tests := []struct {
		name     string
		body     map[string]string
		wantCode gen.ErrorCode
	}{
		{"wrong password", map[string]string{"password": "not the password", "code": acc.code(e)}, gen.Unauthenticated},
		{"no code", map[string]string{"password": password}, gen.ValidationFailed},
		{"both codes", map[string]string{"password": password, "code": acc.code(e), "recovery_code": acc.codes[0]}, gen.ValidationFailed},
		{"wrong code", map[string]string{"password": password, "code": acc.wrongCode(e)}, gen.TotpInvalid},
		{"wrong recovery code", map[string]string{"password": password, "recovery_code": "00000-00000"}, gen.TotpInvalid},
	}
	for _, tt := range tests {
		if res := c.post("/me/totp/disable", tt.body); res.code(t) != tt.wantCode {
			t.Errorf("%s = %d %s, want %s", tt.name, res.Status, res.Body, tt.wantCode)
		}
	}
	var me gen.Owner
	c.get("/me").decode(t, &me)
	if !me.TotpEnabled {
		t.Fatal("a refused disable turned the second factor off")
	}

	if res := c.post("/me/totp/disable", map[string]string{"password": password, "code": acc.code(e)}); res.Status != http.StatusNoContent {
		t.Fatalf("disable = %d %s", res.Status, res.Body)
	}
	if res := e.login(e.client(), loginBody()); res.Status != http.StatusOK {
		t.Errorf("login after disable = %d %s", res.Status, res.Body)
	}
	if n := e.count(`SELECT count(*) FROM owner_recovery_codes WHERE owner_id = $1`, owner.Id); n != 0 {
		t.Errorf("recovery codes left = %d", n)
	}
	if n := e.count(`SELECT count(*) FROM owner_totp WHERE owner_id = $1`, owner.Id); n != 0 {
		t.Errorf("totp rows left = %d", n)
	}
	c.get("/me").decode(t, &me)
	if me.TotpEnabled {
		t.Error("/me still shows the second factor")
	}

	// Turning it on again makes new recovery codes.
	again := c.enableTotp()
	if again.codes[0] == acc.codes[0] {
		t.Error("the recovery codes did not change")
	}
}

func TestTOTPDisableWithRecoveryCode(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	acc := c.enableTotp()
	if res := c.post("/me/totp/disable", map[string]string{"password": password, "recovery_code": acc.codes[3]}); res.Status != http.StatusNoContent {
		t.Fatalf("disable = %d %s", res.Status, res.Body)
	}
}

func TestTOTPSecretIsEncryptedAtRest(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	owner := c.signup(totpEmail)
	acc := c.enableTotp()

	var stored []byte
	if err := e.pool.QueryRow(t.Context(), `SELECT secret_ciphertext FROM owner_totp WHERE owner_id = $1`, owner.Id).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	// 12 bytes of nonce, 20 of secret, 16 of tag.
	if len(stored) != 48 {
		t.Errorf("ciphertext has %d bytes, want 48", len(stored))
	}
	if bytes.Contains(stored, acc.secret) || bytes.Contains(stored, []byte(auth.EncodeSecret(acc.secret))) {
		t.Error("the row holds the secret in the clear")
	}
}

func TestTOTPOperationsNeedSessionAndCSRF(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	bodies := map[string]any{
		"/me/totp/setup":   nil,
		"/me/totp/confirm": map[string]string{"code": "123456"},
		"/me/totp/disable": map[string]string{"password": password, "code": "123456"},
	}
	signedIn := e.client()
	signedIn.signup(totpEmail)
	for path, body := range bodies {
		if res := e.client().post(path, body); res.Status != http.StatusUnauthorized {
			t.Errorf("%s without a session = %d %s", path, res.Status, res.Body)
		}
		noCSRF := e.client()
		noCSRF.cookies = signedIn.cookies
		noCSRF.noCSRF = true
		if res := noCSRF.post(path, body); res.Status != http.StatusForbidden {
			t.Errorf("%s without the CSRF token = %d %s", path, res.Status, res.Body)
		}
		foreign := e.client()
		foreign.cookies = signedIn.cookies
		foreign.origin = "https://evil.example"
		if res := foreign.post(path, body); res.Status != http.StatusForbidden {
			t.Errorf("%s from another origin = %d %s", path, res.Status, res.Body)
		}
	}
}

// A lock that is written after the code check read the row must still stop a right code. The queries
// that spend a code check the lock themselves, so no timing lets a guess through.
func TestTOTPLockStopsTheQueriesThatSpendACode(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	owner := c.signup(totpEmail)
	acc := c.enableTotp()
	q := sqlcgen.New(e.pool)
	now := e.clock.Now()
	step := auth.Step(now)
	useStep := func() int64 {
		n, err := q.UseTOTPStep(t.Context(), sqlcgen.UseTOTPStepParams{OwnerID: owner.Id, Step: step, Now: now})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	useRecovery := func() int64 {
		n, err := q.UseRecoveryCode(t.Context(), sqlcgen.UseRecoveryCodeParams{
			OwnerID: owner.Id, CodeHash: auth.HashRecoveryCode(acc.codes[0]), Now: now,
		})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	lock := func(until time.Time) {
		if _, err := e.pool.Exec(t.Context(), `UPDATE owner_totp SET locked_until = $2 WHERE owner_id = $1`, owner.Id, until); err != nil {
			t.Fatal(err)
		}
	}
	lock(now.Add(time.Hour))
	if n := useStep(); n != 0 {
		t.Errorf("a right step while locked affected %d rows", n)
	}
	if n := useRecovery(); n != 0 {
		t.Errorf("a right recovery code while locked affected %d rows", n)
	}
	lock(now.Add(-time.Second))
	if n := useStep(); n != 1 {
		t.Errorf("a right step after the lock affected %d rows", n)
	}
	if n := useRecovery(); n != 1 {
		t.Errorf("a right recovery code after the lock affected %d rows", n)
	}
}
