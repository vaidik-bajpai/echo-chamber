package helper

import (
	"context"
	"net/http"

	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
)

type UserContextKey string

const UserContext UserContextKey = "user"

func SetUserContext(r *http.Request, userID, orgID string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), UserContext, &models.UserData{
		ID:    userID,
		OrgID: orgID,
	}))
}

func GetUserContext(r *http.Request) *models.UserData {
	return r.Context().Value(UserContext).(*models.UserData)
}
