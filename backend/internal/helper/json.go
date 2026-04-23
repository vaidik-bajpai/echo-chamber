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

func writeJSON(w http.ResponseWriter, status int, jsonData any) error {
	res, err := json.Marshal(jsonData)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(res); err != nil {
		logger.Error("error ocurred while writing data to connection", zap.Error(err))
		return err
	}

	return nil
}

func WriteError(w http.ResponseWriter, status int, err string) error {
	return writeJSON(w, status, models.ErrRes{
		Status: status,
		Err:    err,
	})
}

func WriteSuccess(w http.ResponseWriter, status int, msg string, data any) error {
	return writeJSON(w, status, models.Res{
		Status: status,
		Msg:    msg,
		Data:   data,
	})
}

func WriteAudio(w http.ResponseWriter, data []byte) error {
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		logger.Error("error ocurred while writing data to connection", zap.Error(err))
		return err
	}
	return nil
}
