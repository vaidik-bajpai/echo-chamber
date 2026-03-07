package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/helper"
	"go.uber.org/zap"
)

type R2Store struct {
	url        string
	bucketName string
	client     *s3.Client
	presigner  *s3.PresignClient
	logger     *zap.Logger
}

func NewR2Store(logger *zap.Logger) *R2Store {
	bucketName := helper.GetEnvStrOrPanic("BUCKET_NAME")
	accountID := helper.GetEnvStrOrPanic("R2_ACCOUNT_ID")
	url := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID)

	accessKeyID := helper.GetEnvStrOrPanic("R2_ACCESS_KEY_ID")
	accessKeySecret := helper.GetEnvStrOrPanic("R2_ACCESS_KEY_SECRET")

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyID, accessKeySecret, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		logger.Panic("error occured while loading r2 store", zap.Error(err))
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = &url
	})

	return &R2Store{
		client:     client,
		presigner:  s3.NewPresignClient(client),
		bucketName: bucketName,
		url:        url,
		logger:     logger,
	}
}

func (s *R2Store) UploadAudio(ctx context.Context, file io.Reader, key string) error {
	contentType := "audio/wav"
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &s.bucketName,
		Key:         &key,
		Body:        file,
		ContentType: &contentType,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *R2Store) DeleteAudio(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucketName,
		Key:    &key,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *R2Store) GetSignedAudioURL(ctx context.Context, key string) (string, error) {
	output, err := s.presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucketName,
		Key:    &key,
	}, s3.WithPresignExpires(time.Hour))
	if err != nil {
		return "", err
	}

	return output.URL, nil
}
