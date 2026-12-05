// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/govue/operator"
)

// refusedVariables returns the variables of every operator.FieldError in err,
// each with the rule it broke.
func refusedVariables(err error) map[string]error {
	out := map[string]error{}
	// errors.As stops at the first match in a joined error, so the walk
	// visits every branch of a joined error itself.
	type joined interface{ Unwrap() []error }
	var walk func(error)
	walk = func(e error) {
		if e == nil {
			return
		}
		var j joined
		if errors.As(e, &j) {
			for _, inner := range j.Unwrap() {
				walk(inner)
			}
			return
		}
		var fe *operator.FieldError
		if errors.As(e, &fe) {
			out[fe.Variable] = fe.Err
		}
	}
	walk(err)
	return out
}

func TestLoadReadsTheOperatorFromTheEnvironment(t *testing.T) {
	t.Parallel()

	changes := map[string]string{
		"OPERATOR_COUNTRY":             "Germany",
		"OPERATOR_PHONE":               "+49 30 1234567",
		"OPERATOR_REPRESENTATIVE":      "Erika Example",
		"OPERATOR_REGISTER":            "Example Register 1",
		"OPERATOR_VAT_ID":              "DE123456789",
		"OPERATOR_CONTENT_RESPONSIBLE": "Erika Example, Example Street 1",
		"OPERATOR_DATA_PROTECTION":     "privacy@example.invalid",
	}
	cfg, err := Load(env(with(validEnv(), changes)))
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	want := operator.Operator{
		Name:               "Example Operator",
		Street:             "Example Street 1",
		PostalCode:         "12345",
		City:               "Example City",
		Email:              "operator@example.invalid",
		Country:            "Germany",
		Phone:              "+49 30 1234567",
		Representative:     "Erika Example",
		Register:           "Example Register 1",
		VATID:              "DE123456789",
		ContentResponsible: "Erika Example, Example Street 1",
		DataProtection:     "privacy@example.invalid",
	}
	if cfg.Operator != want {
		t.Error("Operator differs from the OPERATOR_ variables set")
	}
}

func TestLoadLeavesTheOptionalOperatorFieldsEmpty(t *testing.T) {
	t.Parallel()

	cfg, err := Load(env(validEnv()))
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	want := operator.Operator{
		Name:       "Example Operator",
		Street:     "Example Street 1",
		PostalCode: "12345",
		City:       "Example City",
		Email:      "operator@example.invalid",
	}
	if cfg.Operator != want {
		t.Error("Operator has an optional field set that the environment leaves empty")
	}
}

func TestLoadRefusesAnOperatorThatIsNotComplete(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		changes  map[string]string
		variable string
		want     error
	}{
		{"name unset", map[string]string{"OPERATOR_NAME": ""}, "OPERATOR_NAME", operator.ErrRequired},
		{"street unset", map[string]string{"OPERATOR_STREET": ""}, "OPERATOR_STREET", operator.ErrRequired},
		{"postal code unset", map[string]string{"OPERATOR_POSTAL_CODE": ""}, "OPERATOR_POSTAL_CODE", operator.ErrRequired},
		{"city unset", map[string]string{"OPERATOR_CITY": ""}, "OPERATOR_CITY", operator.ErrRequired},
		{"email unset", map[string]string{"OPERATOR_EMAIL": ""}, "OPERATOR_EMAIL", operator.ErrRequired},
		{"name only white space", map[string]string{"OPERATOR_NAME": "   "}, "OPERATOR_NAME", operator.ErrRequired},
		{"name a placeholder", map[string]string{"OPERATOR_NAME": "TODO"}, "OPERATOR_NAME", operator.ErrPlaceholder},
		{"email without an at sign", map[string]string{"OPERATOR_EMAIL": "operator.example.invalid"}, "OPERATOR_EMAIL", operator.ErrInvalidEmail},
		{"optional phone too long", map[string]string{"OPERATOR_PHONE": strings.Repeat("1", operator.MaxFieldLength+1)}, "OPERATOR_PHONE", operator.ErrTooLong},
		{"optional vat id with a control character", map[string]string{"OPERATOR_VAT_ID": "DE1\x00234"}, "OPERATOR_VAT_ID", operator.ErrControlChar},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := Load(env(with(validEnv(), tc.changes)))
			if err == nil {
				t.Fatal("Load() error = nil, want the operator refused")
			}
			got, ok := refusedVariables(err)[tc.variable]
			if !ok {
				t.Fatalf("Load() error names no field error for %s", tc.variable)
			}
			if !errors.Is(got, tc.want) {
				t.Errorf("%s: rule = %v, want %v", tc.variable, got, tc.want)
			}
		})
	}
}

func TestLoadReportsEveryOperatorProblemNextToTheOthers(t *testing.T) {
	t.Parallel()

	// No operator variable at all, and a bad database setting: the first
	// start shows all of it.
	e := map[string]string{
		"DB_HOST":     "db.example.invalid",
		"DB_NAME":     "wishlist",
		"DB_USER":     "wishlist",
		"DB_PASSWORD": dummyPassword,
		"DB_SSLMODE":  "sometimes",
	}
	_, err := Load(env(e))
	if err == nil {
		t.Fatal("Load() error = nil, want every problem")
	}
	refused := refusedVariables(err)
	for _, variable := range []string{
		operator.EnvName, operator.EnvStreet, operator.EnvPostalCode, operator.EnvCity, operator.EnvEmail,
	} {
		if !errors.Is(refused[variable], operator.ErrRequired) {
			t.Errorf("%s: rule = %v, want %v", variable, refused[variable], operator.ErrRequired)
		}
	}
	if !strings.Contains(err.Error(), "DB_SSLMODE") {
		t.Error("the database problem is missing next to the operator problems")
	}
}

func TestAnOperatorErrorNeverQuotesAValue(t *testing.T) {
	t.Parallel()

	const secretLooking = "Hidden Street Value 9"
	_, err := Load(env(with(validEnv(), map[string]string{
		"OPERATOR_STREET": secretLooking,
		"OPERATOR_EMAIL":  "not-an-address-" + secretLooking,
	})))
	if err == nil {
		t.Fatal("Load() error = nil, want the email refused")
	}
	if strings.Contains(err.Error(), secretLooking) {
		t.Error("the error quotes an operator value")
	}
}

func TestAnOperatorIsNeverPrintedByTheConfig(t *testing.T) {
	t.Parallel()

	cfg, err := Load(env(validEnv()))
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		if got := fmt.Sprintf(verb, cfg.Operator); strings.Contains(got, "Example Street") {
			t.Errorf("%s prints an operator value: %q", verb, got)
		}
	}
}
