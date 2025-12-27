package models

type Transaction struct {
	ID          int    `json:"id"`
	SenderID    string `json:"sender_id"`
	ReceiverID  string `json:"receiver_id"`
	Amount      int64  `json:"amount"` // Correct: Using int64 for precision
	Type        string `json:"type"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}
