package helper

import (
	"encoding/json"
	"net/http"

	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
	"go.uber.org/zap"
)

func ReadJSON(r *http.Request, container any) error {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(container); err != nil {
		return err
	}

	return nil
}

func writeJSON(w http.ResponseWriter, logger *zap.Logger, jsonData any) error {
	res, err := json.Marshal(jsonData)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(res); err != nil {
		logger.Error("error ocurred while writing data to connection", zap.Error(err))
		return err
	}

	return nil
}

func WriteError(w http.ResponseWriter, logger *zap.Logger, status int, err string) error {
	return writeJSON(w, logger, models.ErrRes{
		Status: status,
		Err:    err,
	})
}

func WriteSuccess(w http.ResponseWriter, logger *zap.Logger, status int, msg string, data any) error {
	return writeJSON(w, logger, models.Res{
		Status: status,
		Msg:    msg,
		Data:   data,
	})
}
