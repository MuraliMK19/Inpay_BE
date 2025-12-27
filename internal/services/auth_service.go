package services

import (
	"user-auth-service/internal/repositories"

	"golang.org/x/crypto/bcrypt"

	"user-auth-service/pkg/utils"
)

func Login(userid, password string) (string, error) {
	hashedPwd, err := repositories.GetPasswordByUserid(userid)
	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(password))
	if err != nil {
		return "", err
	}

	token, err := utils.GenerateToken(userid)
	if err != nil {

		return "", err
	}
	return token, nil
}
