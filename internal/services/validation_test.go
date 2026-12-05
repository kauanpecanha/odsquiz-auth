package services

import (
	"strings"
	"testing"

	"github.com/kauanpecanha/odsquiz-auth/internal/apperrors"
)

func TestNormalizeName(t *testing.T) {
	tests := []struct {
		name, want string
		ok         bool
	}{
		{name: "  Ana   Maria ", want: "Ana Maria", ok: true},
		{name: "Maria d'Ávila", want: "Maria d'Ávila", ok: true},
		{name: "Jean-Luc S. Souza", want: "Jean-Luc S. Souza", ok: true},
		{name: "13313"},
		{name: "Ana2"},
		{name: "Ana@Maria"},
		{name: "A"},
		{name: ""},
		{name: strings.Repeat("a", maxNameLength+1)},
	}

	for _, test := range tests {
		got, ok := normalizeName(test.name)
		if ok != test.ok || (ok && got != test.want) {
			t.Errorf("normalizeName(%q) = %q, %v; want %q, %v", test.name, got, ok, test.want, test.ok)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		email, want string
		ok          bool
	}{
		{email: " Ana.Souza@Example.COM ", want: "ana.souza@example.com", ok: true},
		{email: "ana+odsquiz@mail.example.org", want: "ana+odsquiz@mail.example.org", ok: true},
		{email: "ana@example"},
		{email: "ana@example."},
		{email: "Ana <ana@example.com>"},
		{email: "ana@@example.com"},
		{email: "ana example@example.com"},
		{email: ""},
		{email: strings.Repeat("a", 250) + "@x.com"},
	}

	for _, test := range tests {
		got, ok := normalizeEmail(test.email)
		if ok != test.ok || (ok && got != test.want) {
			t.Errorf("normalizeEmail(%q) = %q, %v; want %q, %v", test.email, got, ok, test.want, test.ok)
		}
	}
}

func TestValidPassword(t *testing.T) {
	for password, want := range map[string]bool{
		"1234567":                     false,
		"12345678":                    true,
		"senha com espaços":           true,
		strings.Repeat("a", 72):       true,
		strings.Repeat("a", 73):       false,
		strings.Repeat("ç", 36):       true,
		strings.Repeat("ç", 36) + "a": false,
	} {
		if got := validPassword(password); got != want {
			t.Errorf("validPassword(%q) = %v, want %v", password, got, want)
		}
	}
}

func TestNormalizeLocation(t *testing.T) {
	tests := []struct {
		name              string
		cep, city, state  string
		optional          bool
		wantCEP, wantCity string
		wantState         string
		code              apperrors.Code
	}{
		{name: "official names", cep: "28625-548", city: "nova friburgo", state: "rj", wantCEP: "28625548", wantCity: "Nova Friburgo", wantState: "RJ"},
		{name: "numeric city", cep: "66010000", city: "13313", state: "PA", code: apperrors.CodeInvalidCity},
		{name: "city from another state", cep: "66010000", city: "Nova Friburgo", state: "PA", code: apperrors.CodeInvalidCity},
		{name: "unknown state", cep: "66010000", city: "Belém", state: "XX", code: apperrors.CodeInvalidState},
		{name: "short cep", cep: "6601000", city: "Belém", state: "PA", code: apperrors.CodeInvalidCEP},
		{name: "repeated digits", cep: "11111111", city: "São Paulo", state: "SP", code: apperrors.CodeInvalidCEP},
		{name: "cep from another state", cep: "36958043", city: "Abreu e Lima", state: "PE", code: apperrors.CodeCEPStateMismatch},
		{name: "blank when optional", optional: true},
		{name: "blank when required", code: apperrors.CodeInvalidState},
		{name: "partial when optional", city: "Belém", optional: true, code: apperrors.CodeInvalidState},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cep, city, state, err := normalizeLocation(test.cep, test.city, test.state, test.optional)

			if test.code != "" {
				appErr, ok := apperrors.From(err)
				if !ok || appErr.Code != test.code {
					t.Fatalf("error = %v, want %q", err, test.code)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cep != test.wantCEP || city != test.wantCity || state != test.wantState {
				t.Fatalf("got %q, %q, %q; want %q, %q, %q", cep, city, state, test.wantCEP, test.wantCity, test.wantState)
			}
		})
	}
}
