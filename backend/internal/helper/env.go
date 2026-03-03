package helper

import (
	"os"
)

func GetEnvStrOrPanic(key string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		panic("env variable not set")
	}

	return val
}
