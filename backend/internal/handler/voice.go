package handler

import (
	"context"
	"net/http"

	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"go.uber.org/zap"
)

func (h *HTTPHandler) handleGetVoices(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	user := helper.GetUserContext(r)

	voices, err := h.voiceSvc.GetAllVoices(context.TODO(), user.OrgID, query)
	if err != nil {
		h.logger.Error("failed to get voices", zap.Error(err))
		helper.WriteError(w, http.StatusInternalServerError, "failed to get voices")
		return
	}

	helper.WriteSuccess(w, http.StatusOK, "voices fetched successfully", voices)
}

func (h *HTTPHandler) handleDeleteVoice(w http.ResponseWriter, r *http.Request) {
	voiceID := r.PathValue("voiceID")
	if err := h.validator.Var(voiceID, "required,uuid"); err != nil {
		helper.WriteError(w, http.StatusBadRequest, "invalid voice identifier")
		return
	}

	user := helper.GetUserContext(r)

	err := h.voiceSvc.DeleteVoice(context.TODO(), voiceID, user.OrgID)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "failed to delete voice")
		return
	}

	helper.WriteSuccess(w, http.StatusOK, "voice deleted successfully", nil)
}
