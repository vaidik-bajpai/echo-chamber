package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
	"go.uber.org/zap"

	"github.com/vaidik-bajpai/echo-chamber/backend/internal/db"
	"github.com/vaidik-bajpai/echo-chamber/backend/internal/storage"
)

const voicesDir = "assets/system-voices"

func main() {
	ctx := context.Background()

	dbURL := os.Getenv("POSTGRESQL_CONN_STRING")
	if dbURL == "" {
		log.Fatal("POSTGRESQL_CONN_STRING not set")
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)

	q := db.New(tx)

	r2Client := storage.NewR2Store(zap.NewNop())

	files, err := os.ReadDir(voicesDir)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d voice files\n", len(files))

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if !strings.HasSuffix(file.Name(), ".wav") {
			continue
		}

		name := strings.TrimSuffix(file.Name(), ".wav")
		localPath := filepath.Join(voicesDir, file.Name())

		r2Key := fmt.Sprintf("voices/system/%s.wav", name)

		fmt.Println("Uploading:", name)

		f, err := os.Open(localPath)
		if err != nil {
			log.Fatal(err)
		}

		err = r2Client.UploadAudio(ctx, f, r2Key)
		f.Close()
		if err != nil {
			log.Fatalf("upload failed for %s: %v", name, err)
		}

		fmt.Println("Saving metadata:", name)

		_, err = q.CreateVoice(ctx, db.CreateVoiceParams{
			Name:        name,
			Category:    db.VoiceCategoryGENERAL,
			Language:    "en",
			Variant:     db.VoiceVariantSYSTEM,
			R2ObjectKey: pgtype.Text{String: r2Key, Valid: true},
		})

		if err != nil {
			log.Fatalf("DB insert failed: %v", err)
		}

		fmt.Println("Seeded:", name)
	}

	err = tx.Commit(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✅ Voice seeding complete")
}
