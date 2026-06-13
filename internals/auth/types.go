// Package auth contains types for authentication
package auth

type SignUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *SignUpRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.Email == "" {
		errors["email"] = "Email is required"
	}

	if r.Password == "" {
		errors["password"] = "Password is required"
	} else if len(r.Password) < 6 {
		errors["password"] = "Password must be at least 6 characters long"
	}

	return errors
}

func (r *SignInRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.Email == "" {
		errors["email"] = "Email is required"
	}

	if r.Password == "" {
		errors["password"] = "Password is required"
	}

	return errors
}

type User struct {
	ID       int32 `json:"id"`
	Email    string
	Password string
}

type SignUpResponse struct {
	Message string `json:"message"`
	UserId  int32  `json:"user_id"`
}

type SignInResponse struct {
	Message string `json:"message"`
	UserId  string `json:"user_id"`
}

type ErrorResponse struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details,omitempty"`
}
