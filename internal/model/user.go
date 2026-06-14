package model

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
	RoleTrial Role = "trial"
)

type User struct {
	ID             int64  `json:"id" db:"id"`
	Role           Role   `json:"role" db:"role"`
	PreferredModel string `json:"preferred_model" db:"preferred_model"`
	DailyLimit     int    `json:"daily_limit" db:"daily_limit"`
	RateLimitSec   int    `json:"rate_limit_sec" db:"rate_limit_sec"`
	CreatedAt      string `json:"created_at" db:"created_at"`
	DailyCount     int    `json:"daily_count" db:"daily_count"`
}
