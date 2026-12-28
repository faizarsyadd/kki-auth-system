package models

import "time"

type User struct {
    ID           string    `json:"id"`
    Email        string    `json:"email"`
    Username     string    `json:"username"`
    PasswordHash string    `json:"-"`
    Role         string    `json:"role"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type Session struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    TokenHash string    `json:"-"`
    UserAgent string    `json:"user_agent"`
    IPAddress string    `json:"ip_address"`
    CreatedAt time.Time `json:"created_at"`
    ExpiresAt time.Time `json:"expires_at"`
}

type UserWithSessionCount struct {
    ID             string    `json:"id"`
    Email          string    `json:"email"`
    Username       string    `json:"username"`
    Role           string    `json:"role"`
    ActiveSessions int       `json:"active_sessions"`
    CreatedAt      time.Time `json:"created_at"`
}
