package dto

type RegisterRequest struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Email     string `json:"email"`
	Password  string `json:"password,omitempty"`
}

type RegisterResponse struct {
	UserID int64 `json:"user_id"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type ValidateUserRequest struct {
	Token string `json:"token"`
}

type ValidateUserResponse struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	Valid  bool   `json:"valid"`
}
