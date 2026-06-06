package httpadapter

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"pollavar-back/internal/core/domain"
	"pollavar-back/internal/core/ports"
)

type registerRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type requestPasswordResetRequest struct {
	Identifier string `json:"identifier"`
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type updateProfileRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type authResponse struct {
	User      userResponse `json:"user"`
	Token     string       `json:"token"`
	ExpiresAt string       `json:"expires_at"`
}

type userResponse struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Username           string `json:"username"`
	Email              string `json:"email"`
	Role               string `json:"role"`
	MustChangePassword bool   `json:"must_change_password"`
	CreatedAt          string `json:"created_at"`
}

func (a *API) register(w http.ResponseWriter, req *http.Request) {
	var payload registerRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	result, err := a.auth.Register(req.Context(), ports.RegisterUserInput{
		Name:     payload.Name,
		Username: payload.Username,
		Email:    payload.Email,
		Password: payload.Password,
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"data": mapAuthResult(result),
	})
}

func (a *API) login(w http.ResponseWriter, req *http.Request) {
	var payload loginRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	result, err := a.auth.Login(req.Context(), ports.LoginInput{
		Identifier: payload.Identifier,
		Password:   payload.Password,
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapAuthResult(result),
	})
}

func (a *API) profile(w http.ResponseWriter, req *http.Request) {
	user, err := a.auth.Profile(req.Context(), bearerToken(req.Header.Get("Authorization")))
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapUser(user),
	})
}

func (a *API) updateProfile(w http.ResponseWriter, req *http.Request) {
	var payload updateProfileRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	user, err := a.auth.UpdateProfile(req.Context(), ports.UpdateProfileInput{
		Token:    bearerToken(req.Header.Get("Authorization")),
		Name:     payload.Name,
		Username: payload.Username,
		Email:    payload.Email,
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": mapUser(user),
	})
}

func (a *API) changePassword(w http.ResponseWriter, req *http.Request) {
	var payload changePasswordRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	err := a.auth.ChangePassword(req.Context(), ports.ChangePasswordInput{
		Token:           bearerToken(req.Header.Get("Authorization")),
		CurrentPassword: payload.CurrentPassword,
		NewPassword:     payload.NewPassword,
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeNoContent(w)
}

func (a *API) requestPasswordReset(w http.ResponseWriter, req *http.Request) {
	var payload requestPasswordResetRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	err := a.auth.RequestPasswordReset(req.Context(), ports.RequestPasswordResetInput{
		Identifier: payload.Identifier,
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeNoContent(w)
}

func (a *API) resetPassword(w http.ResponseWriter, req *http.Request) {
	var payload resetPasswordRequest
	if err := decodeJSON(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	err := a.auth.ResetPassword(req.Context(), ports.ResetPasswordInput{
		Token:       payload.Token,
		NewPassword: payload.NewPassword,
	})
	if err != nil {
		writeAuthError(w, err)
		return
	}

	writeNoContent(w)
}

func decodeJSON(req *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(req.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func bearerToken(value string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(value, prefix) {
		return ""
	}

	return strings.TrimSpace(strings.TrimPrefix(value, prefix))
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input")
	case errors.Is(err, domain.ErrUserAlreadyExists):
		writeError(w, http.StatusConflict, "user_already_exists")
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials")
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}

func mapAuthResult(result ports.AuthResult) authResponse {
	return authResponse{
		User:      mapUser(result.User),
		Token:     result.Token,
		ExpiresAt: result.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func mapUser(user domain.User) userResponse {
	return userResponse{
		ID:                 user.ID,
		Name:               user.Name,
		Username:           user.Username,
		Email:              user.Email,
		Role:               string(user.Role),
		MustChangePassword: user.MustChangePassword,
		CreatedAt:          user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
