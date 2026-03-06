package middleware

import (
	"go.uber.org/zap"
)

type Middleware struct {
	logger *zap.Logger
}

func NewMiddleware(l *zap.Logger) *Middleware {
	return &Middleware{
		logger: l,
	}
}
