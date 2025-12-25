package services

import (
	"golang.org/x/crypto/bcrypt"
	"user-auth-service/internal/repositories"
)

func ValidateUser(userid, password string) bool {
	hashedPwd, err := repositories.GetPasswordByUserid(userid)
	if err != nil {
		return false
	}
	err = bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(password))
	return err == nil
}
