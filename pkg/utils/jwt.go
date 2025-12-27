package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtsecret = []byte("my_super_secret_key")

func GenerateToken(userid string) (string, error) {
	claims := jwt.MapClaims{
		"userid": userid,
		"exp":    time.Now().Add(24 * time.Hour).Unix(),
		"iat":    time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtsecret)
}
