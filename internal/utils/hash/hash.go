package utilsHash

import (
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) ([]byte, error) {
	hash_password, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return []byte{}, err
	}
	return hash_password, nil
}

func CheckPassword(password string, request_password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(password), []byte(request_password))
	if err != nil {
		return false, err
	}
	return true, nil
}
