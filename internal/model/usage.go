package model

type UsageLog struct {
	ID         int64   `json:"id" db:"id"`
	UserID     int64   `json:"user_id" db:"user_id"`
	Action     string  `json:"action" db:"action"`
	TokensUsed int64   `json:"tokens_used" db:"tokens_used"`
	Cost       float64 `json:"cost" db:"cost"`
	Endpoint   string  `json:"endpoint" db:"endpoint"`
	StatusCode int     `json:"status_code" db:"status_code"`
	CreatedAt  string  `json:"created_at" db:"created_at"`
}
