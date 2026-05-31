package model

import "time"

// Activity is a Kafka message DTO — NOT a database table.
// It is serialized to JSON, AES-encrypted, JWT-wrapped, then published to Redpanda.
type Activity struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	AccountType string    `json:"account_type"`
	ProjectID   string    `json:"project_id"`
	ProjectRole string    `json:"project_role"`
	SessionID   string    `json:"session_id"`
	Method      string    `json:"method"`
	Path        string    `json:"path"`
	IP          string    `json:"ip"`
	UserAgent   string    `json:"user_agent"`
	Country     string    `json:"country"`
	Continent   string    `json:"continent"`
	StatusCode  int       `json:"status_code"`
	Timestamp   time.Time `json:"timestamp"`
	Action      string    `json:"action"`
}
