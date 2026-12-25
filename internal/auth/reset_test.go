// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"regexp"
	"testing"
)

func TestResetPasswordForm(t *testing.T) {
	t.Parallel()
	form := regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]{5}(-[0-9a-hjkmnp-tv-z]{5}){3}$`)
	seen := map[string]bool{}
	for range 100 {
		password, err := randomCode(resetPasswordGroups)
		if err != nil {
			t.Fatal(err)
		}
		if !form.MatchString(password) {
			t.Fatalf("password %q does not have the form %s", password, form)
		}
		if seen[password] {
			t.Fatalf("password %q came twice", password)
		}
		seen[password] = true
	}
}
