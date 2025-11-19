package main

// User represents a user in the system
type User struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Password  string `json:"-"` // Don't include in JSON
	CreatedAt string `json:"created_at"`
}

// RegisterRequest represents user registration
type RegisterRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// LoginRequest represents user login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse represents login response with token
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

