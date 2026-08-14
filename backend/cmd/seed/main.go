// Seed script: loads mock regulations from data/mock_regulations.json (or
// built-in MockItems if the file is missing) and runs the full pipeline
// (AI enrichment, risk scoring, task generation).
//
//   go run ./cmd/seed
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/compliance-copilot/backend/internal/ai"
	"github.com/compliance-copilot/backend/internal/config"
	"github.com/compliance-copilot/backend/internal/db"
	"github.com/compliance-copilot/backend/internal/logger"
	"github.com/compliance-copilot/backend/internal/notifications"
	"github.com/compliance-copilot/backend/internal/scraper"
	"github.com/compliance-copilot/backend/internal/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	lg := logger.New("info")
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	var analyzer ai.Analyzer = ai.NewHeuristic()
	if cfg.GeminiConfigured() {
		analyzer = ai.NewFallback(ai.NewGemini(cfg.GeminiAPIKey, cfg.GeminiModel), lg)
	}

	mockFile := cfg.MockRegulationsFile
	if mockFile == "" {
		mockFile = "data/mock_regulations.json"
	}
	svc := &services.IngestService{
		Scraper:       scraper.New(cfg.ScraperTimeout, true, mockFile),
		Analyzer:      analyzer,
		Regs:          db.NewRegulationRepo(pool),
		Impacts:       db.NewImpactRepo(pool),
		Risks:         db.NewRiskRepo(pool),
		Tasks:         db.NewTaskRepo(pool),
		Notifications: db.NewNotificationRepo(pool),
		Notifier:      notifications.NoopNotifier{}, // never email from seed
		Recipients:    cfg.AlertRecipients,
		Log:           lg,
	}

	res, err := svc.Run(ctx)
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Fprintln(os.Stdout, string(out))
}
