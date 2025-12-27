package repositories

import "user-auth-service/internal/config"

func GetPasswordByUserid(userid string) (string, error) {
	var hashedPassword string

	query := "SELECT password FROM users WHERE userid=$1"
	err := config.DB.QueryRow(query, userid).Scan(&hashedPassword)

	return hashedPassword, err
}
