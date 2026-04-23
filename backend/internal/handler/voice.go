package handler

import (
	"context"
	"io"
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

func (h *HTTPHandler) handleGetVoiceAudio(w http.ResponseWriter, r *http.Request) {
	user := helper.GetUserContext(r)

	voiceID := r.PathValue("voiceID")
	voice, err := h.voiceSvc.GetVoiceByID(context.TODO(), voiceID, user.OrgID)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not fetch the generation")
		return
	}

	if !voice.R2ObjectKey.Valid || voice.R2ObjectKey.String == "" {
		helper.WriteError(w, http.StatusInternalServerError, "audio is not available yet")
		return
	}

	signedURL, err := h.genSvc.GetSignedAudioURL(context.TODO(), voice.R2ObjectKey.String)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not fetch the safe url")
		return
	}

	audioResp, err := http.Get(signedURL)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not fetch the audio")
		return
	}
	defer audioResp.Body.Close()

	audio, err := io.ReadAll(audioResp.Body)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not read the audio")
		return
	}

	helper.WriteAudio(w, audio, (*string)(&voice.Variant))
}
