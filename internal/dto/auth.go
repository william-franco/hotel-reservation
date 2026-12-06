package dto

// ClientRegisterRequest is the body for POST /auth/client/register.
type ClientRegisterRequest struct {
	Name       string `json:"name" example:"Ana Silva"`
	Email      string `json:"email" example:"ana@example.com"`
	Password   string `json:"password" example:"secret123"`
	Phone      string `json:"phone" example:"+5511999999999"`
	CEP        string `json:"cep" example:"01310100"`
	Number     string `json:"number" example:"100"`
	Complement string `json:"complement,omitempty" example:"Apto 12"`
}

// LoginRequest is the body for login endpoints.
type LoginRequest struct {
	Email    string `json:"email" example:"ana@example.com"`
	Password string `json:"password" example:"secret123"`
}

// AuthResponse is returned after login/register.
type AuthResponse struct {
	Token string      `json:"token"`
	Role  string      `json:"role" example:"client"`
	User  UserProfile `json:"user"`
}

// UserProfile is public user data.
type UserProfile struct {
	ID        int64  `json:"id" example:"1"`
	Name      string `json:"name" example:"Ana Silva"`
	Email     string `json:"email" example:"ana@example.com"`
	CreatedAt string `json:"created_at,omitempty" example:"2026-01-01T00:00:00Z"`
}

// ErrorResponse is a generic API error.
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

// HealthResponse is the JSON body for GET /health.
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}