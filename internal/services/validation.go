package services

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kauanpecanha/odsquiz-auth/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-auth/internal/places"
)

const (
	maxNameLength     = 100
	maxEmailLength    = 254
	minPasswordLength = 8
	// bcrypt only uses the first 72 bytes of a password.
	maxPasswordBytes = 72
)

// normalizeName collapses spaces and accepts letters joined by spaces, hyphens, apostrophes and periods.
func normalizeName(name string) (string, bool) {
	name = strings.Join(strings.Fields(name), " ")
	letters := 0

	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			letters++
		case unicode.Is(unicode.Mn, r) || strings.ContainsRune(" -'’.", r):
		default:
			return "", false
		}
	}

	return name, letters >= 2 && utf8.RuneCountInString(name) <= maxNameLength
}

// normalizeEmail lowercases the address and accepts a bare RFC 5322 address with a dotted domain.
func normalizeEmail(email string) (string, bool) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > maxEmailLength {
		return "", false
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", false
	}

	domain := email[strings.LastIndex(email, "@")+1:]
	return email, strings.Contains(strings.Trim(domain, "."), ".")
}

func validPassword(password string) bool {
	return utf8.RuneCountInString(password) >= minPasswordLength && len(password) <= maxPasswordBytes
}

// normalizeLocation keeps the CEP digits, uppercases the UF and replaces the city with its official
// IBGE name. When optional, the three fields may all be blank.
func normalizeLocation(cep, city, state string, optional bool) (string, string, string, error) {
	cep = nonDigits.ReplaceAllString(cep, "")
	state = strings.ToUpper(strings.TrimSpace(state))
	city = strings.TrimSpace(city)

	if optional && cep == "" && city == "" && state == "" {
		return "", "", "", nil
	}

	if !places.ValidState(state) {
		return "", "", "", apperrors.BadRequest(apperrors.CodeInvalidState, nil)
	}

	official, ok := places.City(state, city)
	if !ok {
		return "", "", "", apperrors.BadRequest(apperrors.CodeInvalidCity, nil)
	}

	if !places.ValidCEP(cep) {
		return "", "", "", apperrors.BadRequest(apperrors.CodeInvalidCEP, nil)
	}

	if !places.CEPInState(cep, state) {
		return "", "", "", apperrors.BadRequest(apperrors.CodeCEPStateMismatch, nil)
	}

	return cep, official, state, nil
}
