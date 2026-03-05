package main

import (
	"flag"
	"fmt"
	"net/http"

	"github.com/clerkinc/clerk-sdk-go/clerk"
	"github.com/go-playground/validator/v10"
	_ "github.com/joho/godotenv/autoload"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/handler"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/middleware"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/store"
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

	logger.Info("creating clerk client")
	clerkSecret := helper.GetEnvStrOrPanic("CLERK_SECRET_KEY")
	clerkClient, err := clerk.NewClient(clerkSecret)
	if err != nil {
		logger.Panic("error occured while establishing clerk client", zap.Error(err))
	}

	logger.Info("loading initialising object store connection")
	storeClient := store.NewR2Store(logger)

	logger.Info("initialising middleware package")
	m := middleware.NewMiddleware(logger, clerkClient)

	logger.Info("loading request handlers")
	hdl := handler.NewHTTPHandler(config, logger, validate, m, storeClient)

	logger.Info("setting up server routes")
	r := hdl.SetupRoutes()

	logger.Info("starting the server", zap.String("host", config.Host), zap.Int("port", config.Port))
	http.ListenAndServe(fmt.Sprintf("%s:%d", config.Host, config.Port), r)
}
