// internal/utils/Hash.go: setup the bcrypt usage to manage encrypted passwords (hash and compare)
package utils

import "golang.org/x/crypto/bcrypt"

// PasswordCost is the bcrypt cost of new hashes. Each step doubles the time; 12 takes about 0.35 s on
// the service's single vCPU, and every signup and login waits for it.
const PasswordCost = 12

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), PasswordCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	if password == "" || hash == "" {
		return false
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// NeedsRehash reports whether a stored hash was made with a cost other than PasswordCost.
func NeedsRehash(hash string) bool {
	cost, err := bcrypt.Cost([]byte(hash))
	return err == nil && cost != PasswordCost
}
