package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
	"go.uber.org/zap"
)

type Handler interface {
	// health check
	handlerHealthCheck(w http.ResponseWriter, r *http.Request)
}

type HTTPHandler struct {
	config *models.Config
	logger *zap.Logger
}

func NewHTTPHandler(cfg *models.Config, l *zap.Logger, v *validator.Validate) *HTTPHandler {
	return &HTTPHandler{
		config: cfg,
		logger: l,
	}
}

func (h *HTTPHandler) SetupRoutes() *chi.Mux {
	r := chi.NewRouter()

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", h.handlerHealthCheck)
	})

	return r
}

func (h *HTTPHandler) handlerHealthCheck(w http.ResponseWriter, r *http.Request) {
	helper.WriteSuccess(w, h.logger, http.StatusOK, "server is healthy", h.config)
}
