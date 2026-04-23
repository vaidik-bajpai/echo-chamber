package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
	"go.uber.org/zap"
)

func (h *HTTPHandler) handleGetGenerationByID(w http.ResponseWriter, r *http.Request) {
	user := helper.GetUserContext(r)

	id := r.PathValue("generationID")
	if err := h.validator.Var(id, "required,uuid"); err != nil {
		helper.WriteError(w, http.StatusBadRequest, "invalid generation id")
		return
	}

	generation, err := h.genSvc.GetByID(context.TODO(), id, user.OrgID)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not fetch the generation from the server")
		return
	}

	helper.WriteSuccess(w, http.StatusOK, "fetched the generation successfully", map[string]any{
		"generation": generation,
		"audioUrl":   fmt.Sprintf("/api/audio/%s", generation.ID),
	})
}

func (h *HTTPHandler) handleGetAllGenerations(w http.ResponseWriter, r *http.Request) {
	user := helper.GetUserContext(r)

	generations, err := h.genSvc.GetAll(context.TODO(), user.OrgID)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not fetch generations")
		return
	}

	helper.WriteSuccess(w, http.StatusOK, "fetched all generations successfully", map[string]any{
		"generations": generations,
	})
}

func (h *HTTPHandler) handleCreateGeneration(w http.ResponseWriter, r *http.Request) {
	user := helper.GetUserContext(r)

	var createTTS models.CreateGeneration
	if err := helper.ReadJSON(r, &createTTS); err != nil {
		helper.WriteError(w, http.StatusBadRequest, "invalid create generation payload")
		return
	}
	h.logger.Info("updated tts request", zap.Any("payload", createTTS))

	createTTS.SetDefaults()

	if err := h.validator.Struct(createTTS); err != nil {
		helper.WriteError(w, http.StatusBadRequest, "invalid generation payload")
		return
	}

	voiceMetadata, err := h.voiceSvc.GetVoiceByID(context.TODO(), createTTS.VoiceID, user.OrgID)
	if err != nil {
		helper.WriteError(w, http.StatusNotFound, "voice not found")
		return
	}

	if !voiceMetadata.R2ObjectKey.Valid || voiceMetadata.R2ObjectKey.String == "" {
		helper.WriteError(w, http.StatusNotFound, "voice audio not found")
		return
	}

	createTTS.VoiceKey = voiceMetadata.R2ObjectKey.String
	h.logger.Info("updated tts request", zap.Any("payload", createTTS))

	genID, err := h.genSvc.CreateGeneration(context.TODO(), user.OrgID, voiceMetadata, &createTTS.TTSRequest)
	if err != nil {
		h.logger.Error("error occured", zap.Error(err))
		helper.WriteError(w, http.StatusInternalServerError, "could not create the generation")
		return
	}

	helper.WriteSuccess(w, http.StatusOK, "successfully created the generation", map[string]string{
		"generationID": genID,
	})
}

func (h *HTTPHandler) handleGetGeneratedAudio(w http.ResponseWriter, r *http.Request) {
	user := helper.GetUserContext(r)

	generationID := r.PathValue("generationID")
	generation, err := h.genSvc.GetCompleteGeneration(context.TODO(), user.OrgID, generationID)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not fetch the generation")
		return
	}

	if !generation.R2ObjectKey.Valid || generation.R2ObjectKey.String == "" {
		helper.WriteError(w, http.StatusInternalServerError, "audio is not available for the generation yet")
		return
	}

	signedURL, err := h.genSvc.GetSignedAudioURL(context.TODO(), generation.R2ObjectKey.String)
	if err != nil {
		helper.WriteError(w, http.StatusInternalServerError, "could not fetch safe url")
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

	helper.WriteAudio(w, audio, nil)
}
