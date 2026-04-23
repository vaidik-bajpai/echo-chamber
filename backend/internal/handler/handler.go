package handler

import (
	"net/http"

	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/go-playground/validator/v10"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/middleware"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/service"
	"go.uber.org/zap"
)

type Handler interface {
	// health check
	handlerHealthCheck(w http.ResponseWriter, r *http.Request)
}

type HTTPHandler struct {
	config      *models.Config
	logger      *zap.Logger
	middlewares *middleware.Middleware
	validator   *validator.Validate
	voiceSvc    *service.VoiceService
	genSvc      *service.GenerateService
}

func NewHTTPHandler(cfg *models.Config, l *zap.Logger, v *validator.Validate, m *middleware.Middleware, voiceSvc *service.VoiceService, genSvc *service.GenerateService) *HTTPHandler {
	return &HTTPHandler{
		config:      cfg,
		logger:      l,
		validator:   v,
		middlewares: m,
		voiceSvc:    voiceSvc,
		genSvc:      genSvc,
	}
}

func (h *HTTPHandler) SetupRoutes() *chi.Mux {
	r := chi.NewRouter()

	cors := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})

	r.Use(cors.Handler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", h.handlerHealthCheck)

		r.Route("/voices", func(r chi.Router) {
			r.Use(clerkhttp.WithHeaderAuthorization())
			r.Use(h.middlewares.Authenticate)

			r.Get("/", h.handleGetVoices)
			r.Get("/{voiceID}", h.handleGetVoiceAudio)
			r.Delete("/{voiceID}", h.handleDeleteVoice)
		})

		r.Route("/generations", func(r chi.Router) {
			r.Use(clerkhttp.WithHeaderAuthorization())
			r.Use(h.middlewares.Authenticate)

			r.Get("/{generationID}", h.handleGetGenerationByID)
			r.Get("/", h.handleGetAllGenerations)
			r.Post("/", h.handleCreateGeneration)
		})

		r.Route("/audio", func(r chi.Router) {
			r.Use(clerkhttp.WithHeaderAuthorization())
			r.Use(h.middlewares.Authenticate)

			r.Get("/{generationID}", h.handleGetGeneratedAudio)
		})
	})

	return r
}

func (h *HTTPHandler) handlerHealthCheck(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("health check endpoint hit!")
	helper.WriteSuccess(w, http.StatusOK, "server is healthy", h.config)
}
