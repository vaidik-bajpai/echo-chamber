package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/db"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/storage"
	"go.uber.org/zap"
)

type VoiceService struct {
	store   *db.Store
	storage *storage.R2Store
	logger  *zap.Logger
}

func NewVoiceService(s *db.Store, r2 *storage.R2Store, l *zap.Logger) *VoiceService {
	return &VoiceService{
		store:   s,
		storage: r2,
		logger:  l,
	}
}

func (v *VoiceService) GetAllVoices(ctx context.Context, orgID string, query string) ([]db.GetAllVoicesRow, error) {
	voices, err := v.store.GetAllVoices(ctx, db.GetAllVoicesParams{
		OrgID:       pgtype.Text{String: orgID, Valid: true},
		SearchQuery: query,
	})
	if err != nil {
		return nil, err
	}

	return voices, nil
}

func (v *VoiceService) DeleteVoice(ctx context.Context, voiceID string, orgID string) error {
	r2Key, err := v.store.DeleteVoice(ctx, db.DeleteVoiceParams{
		ID:    voiceID,
		OrgID: pgtype.Text{String: orgID, Valid: true},
	})

	// later add a cron job or retry mechanism so that we can prevent dangling files
	err = v.storage.DeleteAudio(ctx, r2Key.String)
	if err != nil {
		v.logger.Error("failed to delete voice audio", zap.Error(err))
	}

	return nil
}

func (v *VoiceService) GetVoiceByID(ctx context.Context, voiceID string, orgID string) (db.GetVoiceByIDRow, error) {
	voice, err := v.store.GetVoiceByID(ctx, db.GetVoiceByIDParams{
		ID:    voiceID,
		OrgID: pgtype.Text{String: orgID, Valid: true},
	})
	if err != nil {
		return db.GetVoiceByIDRow{}, err
	}

	return voice, nil
}
