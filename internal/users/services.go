package users

import (
	"crypto/rand"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

func hashPass(password string) string {
	cost := bcrypt.DefaultCost

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), cost)

	return string(hashedPassword)
}

func comparePass(password string, hashed string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)); err != nil {
		return false
	}
	return true
}

func generateSessionID() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}
