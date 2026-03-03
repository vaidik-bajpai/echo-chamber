package middleware

import (
	"github.com/clerkinc/clerk-sdk-go/clerk"
	"go.uber.org/zap"
)

type Middleware struct {
	logger *zap.Logger
	client clerk.Client
}

func NewMiddleware(l *zap.Logger, c clerk.Client) *Middleware {
	return &Middleware{
		logger: l,
		client: c,
	}
}
