package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"employee-api/auth"
	"employee-api/models"
	"employee-api/repositories"
)

type AuthHandler struct {
	users     repositories.UserRepository
	jwtSecret string
	tokenTTL  time.Duration
}

func NewAuthHandler(users repositories.UserRepository, jwtSecret string, tokenTTL time.Duration) *AuthHandler {
	return &AuthHandler{
		users:     users,
		jwtSecret: jwtSecret,
		tokenTTL:  tokenTTL,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input models.LoginRequest
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	input.Normalize()
	if validationErrors := input.Validate(); len(validationErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error:   "validation failed",
			Details: validationErrors,
		})
		return
	}

	user, err := h.users.GetByUsername(input.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid username or password"})
			return
		}

		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to fetch user"})
		return
	}

	if err := auth.ComparePassword(user.PasswordHash, input.Password); err != nil {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid username or password"})
		return
	}

	token, err := auth.GenerateToken(h.jwtSecret, user.Username, user.Role, h.tokenTTL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to generate token"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int(h.tokenTTL.Seconds()),
		"user": map[string]any{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}
