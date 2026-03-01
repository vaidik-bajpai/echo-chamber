package main

import (
	"flag"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/handler"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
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

	hdl := handler.NewHTTPHandler(config, logger, validate)
	r := hdl.SetupRoutes()
	http.ListenAndServe(fmt.Sprintf("%s:%d", config.Host, config.Port), r)
}
