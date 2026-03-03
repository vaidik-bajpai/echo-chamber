package middleware

import (
	"net/http"
	"strings"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"go.uber.org/zap"
)

type UserData struct {
	ID                    string               `json:"id"`
	Username              *string              `json:"username"`
	FirstName             *string              `json:"first_name"`
	LastName              *string              `json:"last_name"`
	ProfileImageURL       string               `json:"profile_image_url"`
	PrimaryEmailAddressID *string              `json:"primary_email_address_id"`
	EmailAddresses        []clerk.EmailAddress `json:"email_addresses"`
}

func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			helper.WriteError(w, m.logger, http.StatusUnauthorized, "auth token missing")
			return
		}

		parts := strings.Split(token, " ")
		if len(parts) != 2 && parts[0] != "Bearer" {
			helper.WriteError(w, m.logger, http.StatusUnauthorized, "invalid token format")
			return
		}

		claims, err := m.client.VerifyToken(parts[1])
		if err != nil {
			helper.WriteError(w, m.logger, http.StatusUnauthorized, "invalid auth token")
			return
		}

		user, err := m.client.Users().Read(claims.Claims.Subject)
		if err != nil {
			m.logger.Info("could not print user data", zap.Any("user", user))
		}

		next.ServeHTTP(w, r)
	})
}
