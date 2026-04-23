package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/db"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/handler"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/middleware"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/service"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/storage"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/tts"
	"go.uber.org/zap"
)

func main() {
	config := &models.Config{}
	flag.IntVar(&config.Port, "port", 7676, "server port address")
	flag.StringVar(&config.Env, "env", "development", "server environment")
	flag.StringVar(&config.Host, "host", "localhost", "server host address")
	flag.Parse()

	validate := validator.New()
	if err := validate.Struct(config); err != nil {
		flag.Usage()
		panic(err)
	}

	var logger *zap.Logger
	if config.Env == "development" {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	helper.SetupLogger(logger)

	clerk.SetKey(helper.GetEnvStrOrPanic("CLERK_SECRET_KEY"))

	logger.Info("loading initialising object store connection")
	storage := storage.NewR2Store(logger)

	logger.Info("initialising middleware package")
	m := middleware.NewMiddleware(logger)

	dbClient, err := pgxpool.New(context.Background(), helper.GetEnvStrOrPanic("POSTGRESQL_CONN_STRING"))
	if err != nil {
		logger.Fatal("failed to create database connection", zap.Error(err))
	}

	store := db.NewStore(dbClient)

	voiceSvc := service.NewVoiceService(store, storage, logger)

	ttsClient := tts.NewClient()
	genSvc := service.NewGenerateService(store, storage, logger, ttsClient)

	logger.Info("loading request handlers")
	hdl := handler.NewHTTPHandler(config, logger, validate, m, voiceSvc, genSvc)

	logger.Info("setting up server routes")
	r := hdl.SetupRoutes()

	logger.Info("starting the server", zap.String("host", config.Host), zap.Int("port", config.Port))
	http.ListenAndServe(fmt.Sprintf("%s:%d", config.Host, config.Port), r)
}
