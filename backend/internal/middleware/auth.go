package middleware

import (
	"net/http"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/user"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"go.uber.org/zap"
)

func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.logger.Info("extracting clerk claims from request context")
		claims, ok := clerk.SessionClaimsFromContext(r.Context())
		if !ok {
			helper.WriteError(w, http.StatusUnauthorized, "auth token missing")
			return
		}

		user, err := user.Get(r.Context(), claims.Subject)
		if err != nil {
			helper.WriteError(w, http.StatusUnauthorized, "auth token invalid")
			return
		}

		userID := user.ID
		orgID := claims.ActiveOrganizationID

		if userID == "" || orgID == "" {
			helper.WriteError(w, http.StatusUnauthorized, "auth token invalid: missing user id or org id")
			return
		}

		m.logger.Debug("user authenticated", zap.String("user_id", userID), zap.String("org_id", orgID))

		r = helper.SetUserContext(r, userID, orgID)
		next.ServeHTTP(w, r)
	})
}
