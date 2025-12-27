package models

type LoginRequest struct {
	ID       int64  `json:"id"`
	Userid   string `json:"userid"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}
