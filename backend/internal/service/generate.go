package service

import (
	"bytes"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/db"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/models"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/storage"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/tts"
	"go.uber.org/zap"
)

type GenerateService struct {
	store     *db.Store
	storage   *storage.R2Store
	logger    *zap.Logger
	ttsClient *tts.Client
}

func NewGenerateService(s *db.Store, r2 *storage.R2Store, l *zap.Logger, ttsClient *tts.Client) *GenerateService {
	return &GenerateService{
		store:     s,
		storage:   r2,
		logger:    l,
		ttsClient: ttsClient,
	}
}

func (g *GenerateService) GetByID(ctx context.Context, id string, orgID string) (*db.GetGenerationByIDRow, error) {
	generation, err := g.store.Queries.GetGenerationByID(ctx, db.GetGenerationByIDParams{
		ID:    id,
		OrgID: orgID,
	})
	if err != nil {
		return nil, err
	}

	return &generation, nil
}

func (g *GenerateService) GetAll(ctx context.Context, orgID string) ([]*db.GetAllGenerationsRow, error) {
	generations, err := g.store.Queries.GetAllGenerations(ctx, orgID)
	if err != nil {
		return nil, err
	}

	var res []*db.GetAllGenerationsRow
	for _, gen := range generations {
		res = append(res, &gen)
	}

	return res, err
}

func (g *GenerateService) GetSignedAudioURL(ctx context.Context, objectKey string) (string, error) {
	return g.storage.GetSignedAudioURL(ctx, objectKey)
}

func (g *GenerateService) CreateGeneration(ctx context.Context, orgID string, voice db.GetVoiceByIDRow, payload *models.TTSRequest) (string, error) {
	file, err := g.ttsClient.GenerateAudio(ctx, payload)
	if err != nil {
		return "", err
	}

	generation, err := g.store.CreateGeneration(ctx, db.CreateGenerationParams{
		OrgID:             orgID,
		VoiceID:           pgtype.Text{String: voice.ID, Valid: true},
		VoiceName:         voice.Name,
		Text:              payload.Prompt,
		Temperature:       payload.Temperature,
		TopP:              payload.TopP,
		TopK:              int32(payload.TopK),
		RepetitionPenalty: payload.RepetitionPenalty,
	})
	if err != nil {
		return "", err
	}

	r2ObjectKey := fmt.Sprintf("generation/orgs/%s/%s", orgID, generation.ID)
	fileReader := bytes.NewReader(file)
	if err := g.storage.UploadAudio(ctx, fileReader, r2ObjectKey); err != nil {
		return "", err
	}

	if err := g.store.UpdateGeneration(ctx, db.UpdateGenerationParams{
		ID:          generation.ID,
		R2ObjectKey: pgtype.Text{String: r2ObjectKey, Valid: true},
	}); err != nil {
		return "", err
	}

	return generation.ID, nil
}

func (g *GenerateService) GetCompleteGeneration(ctx context.Context, orgID, genID string) (db.GetCompleteGenByIDRow, error) {
	return g.store.GetCompleteGenByID(ctx, db.GetCompleteGenByIDParams{
		OrgID: orgID,
		ID:    genID,
	})
}
