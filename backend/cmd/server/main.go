package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/compliance-copilot/backend/internal/ai"
	"github.com/compliance-copilot/backend/internal/api"
	"github.com/compliance-copilot/backend/internal/config"
	"github.com/compliance-copilot/backend/internal/db"
	"github.com/compliance-copilot/backend/internal/logger"
	"github.com/compliance-copilot/backend/internal/notifications"
	"github.com/compliance-copilot/backend/internal/scraper"
	"github.com/compliance-copilot/backend/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	gin.SetMode(cfg.GinMode)
	logLevel := "info"
	if cfg.GinMode == "debug" {
		logLevel = "debug"
	}
	lg := logger.New(logLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		lg.Error("db_connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		lg.Error("db_migrate", "err", err)
		os.Exit(1)
	}
	lg.Info("db_ready")

	regs := db.NewRegulationRepo(pool)
	imp := db.NewImpactRepo(pool)
	risks := db.NewRiskRepo(pool)
	tasks := db.NewTaskRepo(pool)
	notes := db.NewNotificationRepo(pool)

	mockFile := ""
	if cfg.UseMockScraper {
		mockFile = cfg.MockRegulationsFile
		if mockFile != "" {
			if _, err := os.Stat(mockFile); err == nil {
				lg.Info("mock_regulations_file", "path", mockFile, "note", "re-read on each ingest; edit to simulate updates")
			} else {
				lg.Warn("mock_regulations_file_missing", "path", mockFile, "fallback", "built-in MockItems()")
			}
		}
	}
	scr := scraper.New(cfg.ScraperTimeout, cfg.UseMockScraper, mockFile)

	var analyzer ai.Analyzer
	if cfg.GeminiConfigured() {
		analyzer = ai.NewFallback(ai.NewGemini(cfg.GeminiAPIKey, cfg.GeminiModel), lg)
		lg.Info("ai_mode", "provider", "gemini_with_heuristic_fallback", "model", cfg.GeminiModel)
	} else {
		analyzer = ai.NewHeuristic()
		lg.Warn("ai_mode", "provider", "heuristic", "reason", "GEMINI_API_KEY not set")
	}

	var notifier notifications.Notifier = notifications.NoopNotifier{}
	if cfg.SMTPConfigured() {
		notifier = notifications.NewSMTP(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom, cfg.AlertRecipients)
		lg.Info("smtp_configured", "host", cfg.SMTPHost, "recipients", cfg.AlertRecipients)
	} else {
		lg.Warn("smtp_not_configured", "reason", "missing SMTP_* env vars — high-risk emails will be skipped")
	}

	ingest := &services.IngestService{
		Scraper: scr, Analyzer: analyzer,
		Regs: regs, Impacts: imp, Risks: risks, Tasks: tasks, Notifications: notes,
		Notifier: notifier, Recipients: cfg.AlertRecipients, Log: lg,
	}

	// Background ticker — best-effort periodic scrape.
	go func() {
		t := time.NewTicker(cfg.IngestInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				lg.Info("scheduled_ingest_start")
				if _, err := ingest.Run(ctx); err != nil {
					lg.Error("scheduled_ingest_error", "err", err)
				}
			}
		}
	}()

	router := api.NewRouter(&api.Deps{Regs: regs, Tasks: tasks, Ingest: ingest, Log: lg})
	addr := ":" + cfg.Port
	lg.Info("http_listen", "addr", addr)
	if err := router.Run(addr); err != nil {
		lg.Error("http_exit", "err", err)
		os.Exit(1)
	}
}
