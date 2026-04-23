package models

type CreateGeneration struct {
	VoiceID string `json:"voice_id" validate:"required,uuid"`
	TTSRequest
}
