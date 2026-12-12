package utils

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestNewHashesUseThePasswordCost(t *testing.T) {
	hash, err := HashPassword("segredo123")
	if err != nil {
		t.Fatal(err)
	}

	if cost, _ := bcrypt.Cost([]byte(hash)); cost != PasswordCost {
		t.Errorf("hash has cost %d, want %d", cost, PasswordCost)
	}
	if NeedsRehash(hash) {
		t.Error("a new hash should not need a rehash")
	}
	if !CheckPasswordHash("segredo123", hash) {
		t.Error("the hash does not match the password")
	}
}

func TestNeedsRehash(t *testing.T) {
	old, err := bcrypt.GenerateFromPassword([]byte("segredo123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	if !NeedsRehash(string(old)) {
		t.Error("a hash of another cost should need a rehash")
	}
	if NeedsRehash("not a bcrypt hash") {
		t.Error("an unreadable hash should be left alone")
	}
}
