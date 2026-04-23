package models

type TTSRequest struct {
	Prompt            string  `json:"prompt" validate:"required,min=1,max=5000"`
	VoiceKey          string  `json:"voice_key"`
	Temperature       float64 `json:"temperature,omitempty"`
	TopP              float64 `json:"top_p,omitempty"`
	TopK              int     `json:"top_k,omitempty"`
	RepetitionPenalty float64 `json:"repetition_penalty,omitempty"`
	NormLoudness      bool    `json:"norm_loudness,omitempty"`
}

func (r *TTSRequest) SetDefaults() {
	if r.Temperature == 0 {
		r.Temperature = 0.8
	}

	if r.TopP == 0 {
		r.TopP = 0.95
	}

	if r.TopK == 0 {
		r.TopK = 1000
	}

	if r.RepetitionPenalty == 0 {
		r.RepetitionPenalty = 1.2
	}
}

type ValidationError struct {
	Loc  []any  `json:"loc"`
	Msg  string `json:"msg"`
	Type string `json:"type"`
}

type HTTPValidationError struct {
	Detail []ValidationError `json:"detail"`
}
