package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration loaded from environment variables.
// A single source of truth avoids scattering os.Getenv calls around the code.
type Config struct {
	Port                  string
	GinMode               string
	DatabaseURL           string
	GeminiAPIKey          string
	GeminiModel           string
	SMTPHost              string
	SMTPPort              int
	SMTPUser              string
	SMTPPassword          string
	SMTPFrom              string
	AlertRecipients       []string
	IngestInterval        time.Duration
	ScraperTimeout        time.Duration
	UseMockScraper        bool
	// MockRegulationsFile is optional. When UseMockScraper is true, each ingest
	// re-reads this path (JSON) so you can edit fixtures without restarting.
	MockRegulationsFile string
}

// Load reads .env (if present) and returns a validated Config.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:            getEnv("PORT", "8080"),
		GinMode:         getEnv("GIN_MODE", "debug"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://copilot:copilot@localhost:5432/compliance_copilot?sslmode=disable"),
		GeminiAPIKey:    getEnv("GEMINI_API_KEY", ""),
		// gemini-1.5-flash often 404s on current Generative Language API; use a supported model.
		GeminiModel: getEnv("GEMINI_MODEL", "gemini-2.0-flash"),
		SMTPHost:        getEnv("SMTP_HOST", ""),
		SMTPUser:        getEnv("SMTP_USER", ""),
		SMTPPassword:    getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:        getEnv("SMTP_FROM", ""),
		AlertRecipients: splitCSV(getEnv("ALERT_RECIPIENTS", "")),
		// Default to mock RBI/SEBI fixtures so local demos do not depend on live sites.
		UseMockScraper: getEnv("USE_MOCK_SCRAPER", "true") == "true",
		// Hot-reloadable JSON (relative to cwd, usually backend/). Set to "-" or "" to use only built-in MockItems().
		MockRegulationsFile: mockRegulationsFileFromEnv(),
	}

	port, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}
	cfg.SMTPPort = port

	ingest, err := strconv.Atoi(getEnv("INGEST_INTERVAL_MINUTES", "60"))
	if err != nil {
		return nil, fmt.Errorf("invalid INGEST_INTERVAL_MINUTES: %w", err)
	}
	cfg.IngestInterval = time.Duration(ingest) * time.Minute

	scrape, err := strconv.Atoi(getEnv("SCRAPER_TIMEOUT_SECONDS", "20"))
	if err != nil {
		return nil, fmt.Errorf("invalid SCRAPER_TIMEOUT_SECONDS: %w", err)
	}
	cfg.ScraperTimeout = time.Duration(scrape) * time.Second

	return cfg, nil
}

func getEnv(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func mockRegulationsFileFromEnv() string {
	v, ok := os.LookupEnv("MOCK_REGULATIONS_FILE")
	if !ok {
		return "data/mock_regulations.json"
	}
	if v == "" || v == "-" {
		return ""
	}
	return v
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// SMTPConfigured returns true when SMTP credentials are present.
// We don't treat missing SMTP as fatal — the app still runs, alerts are just skipped.
func (c *Config) SMTPConfigured() bool {
	return c.SMTPHost != "" && c.SMTPUser != "" && c.SMTPPassword != "" && c.SMTPFrom != "" && len(c.AlertRecipients) > 0
}

// GeminiConfigured returns true when a Gemini API key is present.
// When false we fall back to a deterministic local analyzer so the demo always works.
func (c *Config) GeminiConfigured() bool {
	return c.GeminiAPIKey != ""
}
