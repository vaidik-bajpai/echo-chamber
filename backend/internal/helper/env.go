package helper

import (
	"os"

	"go.uber.org/zap"
)

var logger *zap.Logger

func SetupLogger(l *zap.Logger) {
	logger = l
}

func GetEnvStrOrPanic(key string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		logger.Panic("env variable not set", zap.String("key", key))
	}

	return val
}
