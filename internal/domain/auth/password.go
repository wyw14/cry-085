package auth

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
)

var ErrPassword = errors.New("password policy rejected")

func HashPassword(password string) ([]byte, error) {
	if len(password) < 12 {
		return nil, ErrPassword
	}
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}
func CheckPassword(hash []byte, password string) bool {
	return bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
}
