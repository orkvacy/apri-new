// Package auth implements cookie-session authentication for admin users.
package auth

import (
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// BcryptCost is the bcrypt work factor for password hashes.
const BcryptCost = 12

// HashPassword returns a bcrypt hash of pw.
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), BcryptCost)
	return string(b), err
}

// CheckPassword reports whether pw matches hash.
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// burnDummy compares against a throwaway hash so that logins for unknown
// emails take about as long as real ones.
func burnDummy(pw string) {
	dummyOnce.Do(func() {
		dummyHash, _ = HashPassword("dummy-password-for-timing")
	})
	_ = CheckPassword(dummyHash, pw)
}
